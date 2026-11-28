
package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"testing"

	"my-rpc/internal/framing"
	"my-rpc/internal/protocol"
)

// readRequest reads and decodes one RPC request from a connection.
func readRequest(conn net.Conn) (protocol.Request, error) {
	payload, err := framing.ReadFrame(conn)
	if err != nil {
		return protocol.Request{}, err
	}

	return protocol.DecodeRequest(payload)
}

// writeResponse writes a protocol response as a framed message.
func writeResponse(
	conn net.Conn,
	response protocol.Response,
) error {
	payload, err := protocol.EncodeResponse(response)
	if err != nil {
		return err
	}

	return framing.WriteFrame(conn, payload)
}

// TestRemoteErrorAndConnectionReuse verifies that a valid remote
// application error does not invalidate the TCP connection.
func TestRemoteErrorAndConnectionReuse(t *testing.T) {
	clientConn, serverConn := net.Pipe()

	rpcClient, err := New(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer rpcClient.Close()
	defer serverConn.Close()

	serverDone := make(chan error, 1)

	go func() {
		// First request: return a remote method-not-found error.
		firstRequest, err := readRequest(serverConn)
		if err != nil {
			serverDone <- err
			return
		}

		errorResponse, err := protocol.NewErrorResponse(
			firstRequest.ID,
			protocol.CodeMethodNotFound,
			"method not found",
		)
		if err != nil {
			serverDone <- err
			return
		}

		if err := writeResponse(serverConn, errorResponse); err != nil {
			serverDone <- err
			return
		}

		// Second request: return a successful result.
		secondRequest, err := readRequest(serverConn)
		if err != nil {
			serverDone <- err
			return
		}

		successResponse, err := protocol.NewResultResponse(
			secondRequest.ID,
			42,
		)
		if err != nil {
			serverDone <- err
			return
		}

		serverDone <- writeResponse(serverConn, successResponse)
	}()

	var firstResult int

	err = rpcClient.Call(
		"Calculator.Unknown",
		struct{}{},
		&firstResult,
	)

	var remoteErr *RemoteError

	if !errors.As(err, &remoteErr) {
		t.Fatalf("expected RemoteError, got %v", err)
	}

	if remoteErr.Code != protocol.CodeMethodNotFound {
		t.Fatalf(
			"expected error code %d, got %d",
			protocol.CodeMethodNotFound,
			remoteErr.Code,
		)
	}

	var secondResult int

	err = rpcClient.Call(
		"Calculator.Add",
		struct {
			A int `json:"a"`
			B int `json:"b"`
		}{20, 22},
		&secondResult,
	)

	if err != nil {
		t.Fatalf("second Call() failed: %v", err)
	}

	if secondResult != 42 {
		t.Fatalf("expected 42, got %d", secondResult)
	}

	if err := <-serverDone; err != nil {
		t.Fatalf("mock server failed: %v", err)
	}
}

// TestResponseIDMismatch verifies that a response belonging to
// another request invalidates the connection.
func TestResponseIDMismatch(t *testing.T) {
	clientConn, serverConn := net.Pipe()

	rpcClient, err := New(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer rpcClient.Close()
	defer serverConn.Close()

	go func() {
		request, err := readRequest(serverConn)
		if err != nil {
			return
		}

		response, err := protocol.NewResultResponse(
			request.ID+100,
			42,
		)
		if err != nil {
			return
		}

		_ = writeResponse(serverConn, response)
	}()

	var result int

	err = rpcClient.Call(
		"Calculator.Add",
		struct{}{},
		&result,
	)

	if err == nil {
		t.Fatal("expected response ID mismatch error")
	}

	// The client should now reject subsequent calls.
	err = rpcClient.Call(
		"Calculator.Add",
		struct{}{},
		&result,
	)

	if !errors.Is(err, ErrClientUnusable) {
		t.Fatalf(
			"expected ErrClientUnusable, got %v",
			err,
		)
	}
}

// TestMalformedResponse verifies that invalid response JSON
// causes the connection to be invalidated.
func TestMalformedResponse(t *testing.T) {
	clientConn, serverConn := net.Pipe()

	rpcClient, err := New(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer rpcClient.Close()
	defer serverConn.Close()

	go func() {
		_, err := readRequest(serverConn)
		if err != nil {
			return
		}

		// Valid frame, invalid JSON payload.
		_ = framing.WriteFrame(
			serverConn,
			[]byte(`{"id":1,"result":`),
		)
	}()

	var result int

	err = rpcClient.Call(
		"Calculator.Add",
		struct{}{},
		&result,
	)

	if err == nil {
		t.Fatal("expected malformed response error")
	}

	err = rpcClient.Call(
		"Calculator.Add",
		struct{}{},
		&result,
	)

	if !errors.Is(err, ErrClientUnusable) {
		t.Fatalf(
			"expected ErrClientUnusable, got %v",
			err,
		)
	}
}

// TestServerDisconnect verifies that an unexpected server
// disconnect invalidates the client connection.
func TestServerDisconnect(t *testing.T) {
	clientConn, serverConn := net.Pipe()

	rpcClient, err := New(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer rpcClient.Close()

	go func() {
		defer serverConn.Close()

		_, _ = readRequest(serverConn)

		// Server closes without sending a response.
	}()

	var result int

	err = rpcClient.Call(
		"Calculator.Add",
		struct{}{},
		&result,
	)

	if err == nil {
		t.Fatal("expected disconnect error")
	}

	err = rpcClient.Call(
		"Calculator.Add",
		struct{}{},
		&result,
	)

	if !errors.Is(err, ErrClientUnusable) {
		t.Fatalf(
			"expected ErrClientUnusable, got %v",
			err,
		)
	}
}

// TestConcurrentCalls verifies that concurrent callers are safely
// serialized and receive their own corresponding results.
func TestConcurrentCalls(t *testing.T) {
	const totalCalls = 20

	clientConn, serverConn := net.Pipe()

	rpcClient, err := New(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer rpcClient.Close()
	defer serverConn.Close()

	serverDone := make(chan error, 1)

	// Mock server: process requests until all calls are handled.
	go func() {
		for i := 0; i < totalCalls; i++ {
			request, err := readRequest(serverConn)
			if err != nil {
				serverDone <- err
				return
			}

			var args struct {
				Value int `json:"value"`
			}

			if err := json.Unmarshal(request.Params, &args); err != nil {
				serverDone <- err
				return
			}

			response, err := protocol.NewResultResponse(
				request.ID,
				args.Value*2,
			)
			if err != nil {
				serverDone <- err
				return
			}

			if err := writeResponse(serverConn, response); err != nil {
				serverDone <- err
				return
			}
		}

		serverDone <- nil
	}()

	var wg sync.WaitGroup

	errs := make(chan error, totalCalls)

	for i := 0; i < totalCalls; i++ {
		wg.Add(1)

		go func(value int) {
			defer wg.Done()

			var result int

			err := rpcClient.Call(
				"Calculator.Double",
				struct {
					Value int `json:"value"`
				}{Value: value},
				&result,
			)

			if err != nil {
				errs <- fmt.Errorf(
					"call with value %d failed: %w",
					value,
					err,
				)
				return
			}

			expected := value * 2

			if result != expected {
				errs <- fmt.Errorf(
					"value %d: expected %d, got %d",
					value,
					expected,
					result,
				)
			}
		}(i)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Error(err)
	}

	if err := <-serverDone; err != nil {
		t.Fatalf("mock server failed: %v", err)
	}
}

// TestConnectionReuse verifies that multiple sequential RPC calls
// can use the same connection.
func TestConnectionReuse(t *testing.T) {
	clientConn, serverConn := net.Pipe()

	rpcClient, err := New(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer rpcClient.Close()
	defer serverConn.Close()

	serverDone := make(chan error, 1)

	go func() {
		for i := 1; i <= 5; i++ {
			request, err := readRequest(serverConn)
			if err != nil {
				serverDone <- err
				return
			}

			response, err := protocol.NewResultResponse(
				request.ID,
				i*10,
			)
			if err != nil {
				serverDone <- err
				return
			}

			if err := writeResponse(serverConn, response); err != nil {
				serverDone <- err
				return
			}
		}

		serverDone <- nil
	}()

	for i := 1; i <= 5; i++ {
		var result int

		err := rpcClient.Call(
			"Calculator.GetValue",
			struct{}{},
			&result,
		)

		if err != nil {
			t.Fatalf("call %d failed: %v", i, err)
		}

		expected := i * 10

		if result != expected {
			t.Fatalf(
				"call %d: expected %d, got %d",
				i,
				expected,
				result,
			)
		}
	}

	if err := <-serverDone; err != nil {
		t.Fatalf("mock server failed: %v", err)
	}
}

// TestInvalidReply verifies that invalid reply arguments are rejected.
func TestInvalidReply(t *testing.T) {
	clientConn, serverConn := net.Pipe()

	rpcClient, err := New(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer rpcClient.Close()
	defer serverConn.Close()

	tests := []struct {
		name  string
		reply any
	}{
		{
			name:  "nil reply",
			reply: nil,
		},
		{
			name:  "non-pointer reply",
			reply: 42,
		},
		{
			name:  "nil pointer reply",
			reply: (*int)(nil),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rpcClient.Call(
				"Calculator.Add",
				struct{}{},
				tt.reply,
			)

			if !errors.Is(err, ErrInvalidReply) {
				t.Fatalf(
					"expected ErrInvalidReply, got %v",
					err,
				)
			}
		})
	}
}

// TestEmptyConnectionResponse is an additional check for an
// unexpected EOF from the server.
func TestEmptyConnectionResponse(t *testing.T) {
	clientConn, serverConn := net.Pipe()

	rpcClient, err := New(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	defer rpcClient.Close()

	go func() {
		_, _ = readRequest(serverConn)
		_ = serverConn.Close()
	}()

	var result int

	err = rpcClient.Call(
		"Calculator.Add",
		struct{}{},
		&result,
	)

	if err == nil {
		t.Fatal("expected error after server disconnect")
	}

	if !errors.Is(err, ErrClientUnusable) {
		// The first error is the underlying I/O error;
		// this test only requires the call to fail.
		if err == io.EOF {
			t.Fatal("unexpected unwrapped EOF")
		}
	}
}
