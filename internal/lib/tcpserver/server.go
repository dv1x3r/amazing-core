package tcpserver

import (
	"errors"
	"log/slog"
	"net"
	"sync"
	"time"
)

type Server struct {
	name    string
	logger  *slog.Logger
	handler func(net.Conn)

	mu       sync.Mutex
	listener net.Listener
	shutdown bool
}

func New(logger *slog.Logger, name string, handler func(net.Conn)) *Server {
	return &Server{name: name, logger: logger, handler: handler}
}

func (s *Server) ListenAndServe(address string) error {
	s.logger.Info("starting the " + s.name + " server on " + address)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	defer listener.Close()

	s.mu.Lock()
	if s.shutdown {
		s.mu.Unlock()
		return nil
	}
	s.listener = listener
	s.mu.Unlock()

	for {
		conn, err := listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			time.Sleep(1 * time.Second)
			continue
		}
		go s.handler(conn)
	}
}

func (s *Server) Shutdown() {
	s.logger.Info("shutting down the " + s.name + " server")
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shutdown = true
	if s.listener != nil {
		s.listener.Close()
	}
}
