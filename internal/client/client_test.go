package client

import (
	"net"
	"testing"
)

func TestNewRejectsNilConnection(t *testing.T) {
	_, err := New(nil)

	if err != ErrNilConnection {
		t.Fatalf("expected ErrNilConnection, got %v", err)
	}
}

func TestNewCreatesClient(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer serverConn.Close()

	c, err := New(clientConn)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	if c == nil {
		t.Fatal("expected non-nil client")
	}

	if err := c.Close(); err != nil {
		t.Fatalf("Close() returned unexpected error: %v", err)
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer serverConn.Close()

	c, err := New(clientConn)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	if err := c.Close(); err != nil {
		t.Fatalf("first Close() failed: %v", err)
	}

	if err := c.Close(); err != nil {
		t.Fatalf("second Close() failed: %v", err)
	}
}