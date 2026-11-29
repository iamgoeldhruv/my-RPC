package client

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"my-rpc/internal/rpcserver"
	"my-rpc/internal/transport/tcp"
)

func startTestRPCServer(t *testing.T) *Client {
	t.Helper()
	rpcServer := rpcserver.NewServer()
	if err := rpcServer.Register("Calculator", &Calculator{}); err != nil {
		t.Fatalf("register Calculator service: %v", err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("create TCP listener: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	tcpServer := tcp.NewServer(
		tcp.Config{
			Address:         listener.Addr().String(),
			ReadTimeout:     5 * time.Second,
			WriteTimeout:    5 * time.Second,
			ShutdownTimeout: 5 * time.Second,
		},
		rpcServer,
		logger,
	)

	ctx, cancel := context.WithCancel(context.Background())

	serverDone := make(chan struct{})

	go func() {
		defer close(serverDone)
		if err := tcpServer.Serve(ctx, listener); err != nil {
			t.Errorf("TCP server failed: %v", err)
		}
	}()

	var rpcClient *Client

	t.Cleanup(func() {
		if rpcClient != nil {
			_ = rpcClient.Close()
		}

		cancel()

		select {
		case <-serverDone:
		case <-time.After(6 * time.Second):
			t.Error("TCP server did not shut down in time")
		}
	})

	// 7. Connect the RPC client.
	rpcClient, err = DialContext(
		context.Background(),
		listener.Addr().String(),
	)
	if err != nil {
		t.Fatalf("dial RPC server: %v", err)
	}

	return rpcClient
}


func TestCalculatorAddAndSubtract(t *testing.T) {
    rpcClient := startTestRPCServer(t)

    tests := []struct {
        name     string
        method   string
        args     CalculatorArgs
        expected int
    }{
        {
            name:     "Add positive numbers",
            method:   "Calculator.Add",
            args:     CalculatorArgs{A: 10, B: 5},
            expected: 15,
        },
        {
            name:     "Subtract positive numbers",
            method:   "Calculator.Subtract",
            args:     CalculatorArgs{A: 10, B: 5},
            expected: 5,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            var reply int

            err := rpcClient.Call(
                tt.method,
                &tt.args,
                &reply,
            )

            if err != nil {
                t.Fatalf(
                    "%s RPC call failed: %v",
                    tt.method,
                    err,
                )
            }

            if reply != tt.expected {
                t.Errorf(
                    "%s: expected %d, got %d",
                    tt.method,
                    tt.expected,
                    reply,
                )
            }
        })
    }
}

func TestCalculatorMultiplyAndDivide(t *testing.T) {
    rpcClient := startTestRPCServer(t)

    tests := []struct {
        name          string
        method        string
        args          CalculatorArgs
        expected      int
        expectedError bool
    }{
        {
            name:     "Multiply positive numbers",
            method:   "Calculator.Multiply",
            args:     CalculatorArgs{A: 10, B: 5},
            expected: 50,
        },
        {
            name:     "Divide positive numbers",
            method:   "Calculator.Divide",
            args:     CalculatorArgs{A: 20, B: 5},
            expected: 4,
        },
        {
            name:          "Divide by zero",
            method:        "Calculator.Divide",
            args:          CalculatorArgs{A: 20, B: 0},
            expectedError: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            var reply int

            err := rpcClient.Call(
                tt.method,
                &tt.args,
                &reply,
            )

            if tt.expectedError {
                if err == nil {
                    t.Fatal("expected RPC error, got nil")
                }
                return
            }

            if err != nil {
                t.Fatalf("RPC call failed: %v", err)
            }

            if reply != tt.expected {
                t.Errorf(
                    "expected %d, got %d",
                    tt.expected,
                    reply,
                )
            }
        })
    }
}

func TestRPCErrorDoesNotBreakConnection(t *testing.T) {
    rpcClient := startTestRPCServer(t)

    tests := []struct {
        name   string
        method string
    }{
        {
            name:   "Unknown method",
            method: "Calculator.DoesNotExist",
        },
        {
            name:   "Unknown service",
            method: "UnknownService.Add",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            args := &CalculatorArgs{A: 10, B: 5}
            var reply int

            // First, make an invalid RPC call.
            err := rpcClient.Call(tt.method, args, &reply)

            if err == nil {
                t.Fatalf(
                    "expected RPC error for %q, got nil",
                    tt.method,
                )
            }

            // Now verify that the same connection still works.
            reply = 0

            err = rpcClient.Call(
                "Calculator.Add",
                args,
                &reply,
            )

            if err != nil {
                t.Fatalf(
                    "valid RPC call failed after previous RPC error: %v",
                    err,
                )
            }

            if reply != 15 {
                t.Errorf("expected 15, got %d", reply)
            }
        })
    }
}
