package gsf

import (
	"bufio"
	"bytes"
	"errors"
	"net"
	"sync/atomic"
	"time"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/clientmessagetype"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/serviceclass"
)

const (
	// writeTimeout closes a connection whose client stops reading.
	writeTimeout = 10 * time.Second

	// sendQueueSize is how many messages can wait for a slow client, a full queue closes its connection.
	sendQueueSize = 1024
)

var errSendQueueFull = errors.New("send queue is full")

// Conn is a client connection. One goroutine writes its messages in the order they were queued,
// so a slow client does not block the senders of other players.
type Conn struct {
	netConn  net.Conn
	remoteIP string
	reader   *bufio.Reader
	codec    ProtocolCodec
	onNotify func(NotifyEvent)
	queue    chan func()
	closed   chan struct{}
	platform atomic.Uint32
}

func NewConn(netConn net.Conn, codec ProtocolCodec, onNotify func(NotifyEvent)) *Conn {
	remoteIP, _, _ := net.SplitHostPort(netConn.RemoteAddr().String())
	return &Conn{
		netConn:  netConn,
		remoteIP: remoteIP,
		reader:   bufio.NewReader(netConn),
		codec:    codec,
		onNotify: onNotify,
		queue:    make(chan func(), sendQueueSize),
		closed:   make(chan struct{}),
	}
}

func (c *Conn) RemoteIP() string {
	return c.remoteIP
}

// Platform returns PlatformUnknown until the connection gets its session.
func (c *Conn) Platform() Platform {
	return Platform(c.platform.Load())
}

func (c *Conn) SetPlatform(platform Platform) {
	c.platform.Store(uint32(platform))
}

// Send waits until the message is written and returns the error.
// Only the read loop of the connection calls it, another goroutine would wait for a slow client.
func (c *Conn) Send(header *Header, body Serializable) error {
	sent := make(chan error)
	c.queue <- func() { sent <- c.write(header, body) }
	return <-sent
}

// SendNotify queues the notify and does not wait for the client, the OnNotify hook gets the error.
// The body is written later, it must not change after the call.
func (c *Conn) SendNotify(msgType clientmessagetype.ClientMessageType, body Serializable) {
	header := &Header{
		Flags:    FlagNotify,
		SvcClass: int32(serviceclass.CLIENT),
		MsgType:  int32(msgType),
	}

	startTime := time.Now()
	report := func(err error) {
		if c.onNotify != nil {
			c.onNotify(NotifyEvent{
				Conn:    c,
				Header:  header,
				Body:    body,
				Err:     err,
				Latency: time.Since(startTime),
			})
		}
	}

	select {
	case c.queue <- func() {
		// After the connection is closed, the rest of the queue is dropped without a report.
		if err := c.write(header, body); !errors.Is(err, net.ErrClosed) {
			report(err)
		}
	}:
	default:
		c.netConn.Close()
		report(errSendQueueFull)
	}
}

// writeQueue writes the queued messages until the read loop ends.
func (c *Conn) writeQueue() {
	for {
		select {
		case writeNext := <-c.queue:
			writeNext()
		case <-c.closed:
			return
		}
	}
}

func (c *Conn) write(header *Header, body Serializable) error {
	writer := c.codec.NewWriter(c.Platform())
	if err := wrap.Panic(func() error {
		writer.WriteBool(false)
		writer.WriteObject(header)
		writer.WriteObject(body)
		return nil
	}); err != nil {
		return err
	}

	message := &bytes.Buffer{}
	writer.CommitTo(message)
	message.WriteByte(0)

	packet := &bytes.Buffer{}
	if err := c.codec.WriteLength(packet, message.Len()); err != nil {
		return err
	}
	packet.Write(message.Bytes())

	c.netConn.SetWriteDeadline(time.Now().Add(writeTimeout))
	if _, err := c.netConn.Write(packet.Bytes()); err != nil {
		// The client can have a part of the message, close the connection to end the read loop.
		c.netConn.Close()
		return err
	}
	return nil
}
