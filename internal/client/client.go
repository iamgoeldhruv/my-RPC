package client

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
)

var ErrNilConnection = errors.New("RPC client connection cannot be nil")


type Client struct {
    conn          net.Conn
    callGate      chan struct{}
    nextRequestID atomic.Uint64
    closeOnce     sync.Once
    closeErr      error

    // Accessed only while callGate is held.
    brokenErr error
}



func New(conn net.Conn) (*Client, error) {
    if conn == nil {
        return nil, ErrNilConnection
    }

    return &Client{
        conn:     conn,
        callGate: make(chan struct{}, 1),
    }, nil
}
func DialContext(ctx context.Context, address string) (*Client, error) {
	if ctx == nil {
		return nil, errors.New("dial context cannot be nil")
	}

	if address == "" {
		return nil, errors.New("RPC server address cannot be empty")
	}

	dialer := net.Dialer{}

	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}

	c, err := New(conn)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	return c, nil
}


func (c *Client) Close() error {
	if c == nil {
		return nil
	}

	c.closeOnce.Do(func() {
		if c.conn != nil {
			c.closeErr = c.conn.Close()
		}
	})

	return c.closeErr
}