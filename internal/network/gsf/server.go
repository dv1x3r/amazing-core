package gsf

import (
	"cmp"
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"syscall"
	"time"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/resultcode"
)

// Server handles the messages of the connections, other servers accept them.
type Server struct {
	Router      *Router
	Hooks       ServerHooks
	IdleTimeout time.Duration // closes a connection that sends nothing for this long, zero keeps it open.

	mu       sync.Mutex
	shutdown bool
	conns    map[net.Conn]struct{}

	wg sync.WaitGroup
}

type ServerHooks struct {
	OnConnect    func(conn *Conn)
	OnDisconnect func(conn *Conn, reason string)
	OnUnhandled  func(conn *Conn, header *Header, data []byte)
	OnRequest    func(event RequestEvent)
	OnNotify     func(event NotifyEvent)
}

type RequestEvent struct {
	Conn           *Conn
	RequestHeader  *Header
	ResponseHeader *Header
	RequestBody    Deserializable
	ResponseBody   Serializable
	Err            error
	Latency        time.Duration
	Dropped        bool
}

type NotifyEvent struct {
	Conn    *Conn
	Header  *Header
	Body    Serializable
	Err     error
	Latency time.Duration
}

// ServeConn handles the messages of a connection until it ends and closes it.
func (s *Server) ServeConn(conn net.Conn, codec ProtocolCodec) {
	s.mu.Lock()
	if s.shutdown {
		s.mu.Unlock()
		conn.Close()
		return
	}
	if s.conns == nil {
		s.conns = map[net.Conn]struct{}{}
	}
	s.conns[conn] = struct{}{}
	s.wg.Add(1)
	s.mu.Unlock()

	defer s.wg.Done()
	defer func() {
		s.mu.Lock()
		delete(s.conns, conn)
		s.mu.Unlock()
	}()
	defer conn.Close()
	s.handleConn(conn, codec)
}

func (s *Server) Shutdown(ctx context.Context) {
	s.mu.Lock()
	s.shutdown = true
	// unblock connections that are waiting for read input
	for conn := range s.conns {
		conn.SetReadDeadline(time.Now())
	}
	s.mu.Unlock()

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// all connections finished gracefully
	case <-ctx.Done():
		// force close all connections
		s.mu.Lock()
		for conn := range s.conns {
			conn.Close()
		}
		s.mu.Unlock()
	}
}

func (s *Server) isShutdown() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.shutdown
}

func (s *Server) handleConn(netConn net.Conn, codec ProtocolCodec) {
	conn := NewConn(netConn, codec, s.Hooks.OnNotify)
	go conn.writeQueue()
	defer close(conn.closed)

	if s.Hooks.OnConnect != nil {
		s.Hooks.OnConnect(conn)
	}

	var err error
	for err == nil {
		if s.IdleTimeout > 0 {
			netConn.SetReadDeadline(time.Now().Add(s.IdleTimeout))
		}
		// Only after the line above, it could have replaced the deadline of Shutdown.
		if s.isShutdown() {
			break
		}
		err = s.processRequest(conn)
	}

	if s.Hooks.OnDisconnect != nil {
		reason := "shutdown"
		if !s.isShutdown() {
			reason = disconnectReason(err)
		}
		s.Hooks.OnDisconnect(conn, reason)
	}
}

// connClosed reports whether the connection is already closed, e.g. the client sends LOGOUT on exit
// and closes the socket without waiting for the response, or an earlier notify has failed.
func connClosed(err error) bool {
	return errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, net.ErrClosed)
}

func disconnectReason(err error) string {
	if errors.Is(err, io.EOF) {
		return "eof"
	}
	if connClosed(err) {
		return "closed"
	}
	// A WebSocket cancels its read at the deadline.
	if errors.Is(err, context.Canceled) {
		return "timeout"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "timeout"
	}
	return err.Error()
}

func (s *Server) processRequest(conn *Conn) error {
	data, err := conn.codec.ReadMessage(conn.reader)
	if err != nil {
		return err
	}

	var header *Header
	var reader BodyReader
	err = wrap.Panic(func() (err error) {
		header, reader, err = conn.codec.Decode(data)
		return err
	})
	if err != nil {
		return err
	}

	handler, ok := s.Router.Lookup(header.SvcClass, header.MsgType)
	if !ok {
		if s.Hooks.OnUnhandled != nil {
			s.Hooks.OnUnhandled(conn, header, data)
		}
		return nil
	}

	req := NewRequest(context.Background(), header, reader, conn)
	res := NewResponse(header)

	startTime := time.Now()
	handlerErr := handler(res, req)
	sendErr := respond(conn, res, handlerErr)

	// A closed connection is not a request error,
	// it is reported as the disconnect reason.
	eventErr := cmp.Or(sendErr, handlerErr)
	if connClosed(sendErr) {
		eventErr = handlerErr
	}

	if s.Hooks.OnRequest != nil {
		s.Hooks.OnRequest(RequestEvent{
			Conn:           conn,
			RequestHeader:  req.Header(),
			ResponseHeader: res.Header(),
			RequestBody:    req.Body(),
			ResponseBody:   res.Body(),
			Err:            eventErr,
			Latency:        time.Since(startTime),
			Dropped:        req.Dropped(),
		})
	}

	// The queued notifies follow the response,
	// after the request is logged.
	if sendErr == nil && handlerErr == nil {
		for _, n := range res.notifies {
			conn.SendNotify(n.MsgType, n.Body)
		}
	}

	// A GSF error is sent to the client as the error response
	// and keeps the connection, any other handler error closes it.
	if sendErr != nil || errors.As(handlerErr, new(Error)) {
		return sendErr
	}
	return handlerErr
}

// respond sends the error response for a GSF error, or the response body if the handler wrote one.
func respond(conn *Conn, res *Response, handlerErr error) error {
	var gsfErr Error
	if errors.As(handlerErr, &gsfErr) {
		res.Header().ResultCode = int32(resultcode.ERR)
		res.Header().AppCode = int32(gsfErr.AppCode())
		res.Header().AppString = gsfErr.Error()
		return conn.send(res.Header(), res.Body())
	}
	if handlerErr != nil || res.Body() == nil {
		return nil
	}
	return conn.send(res.Header(), res.Body())
}
