
package client

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "reflect"
    "time"

    "my-rpc/internal/framing"
    "my-rpc/internal/protocol"
)

var (
    ErrInvalidReply       = errors.New("RPC reply must be a non-nil pointer")
    ErrRequestIDExhausted = errors.New("RPC request ID space exhausted")
    ErrClientUnusable     = errors.New("RPC client connection is unusable")
)

func (c *Client) Call(
    method string,
    args any,
    reply any,
) error {
    return c.CallContext(
        context.Background(),
        method,
        args,
        reply,
    )
}

func (c *Client) CallContext(
    ctx context.Context,
    method string,
    args any,
    reply any,
) error {
    if c == nil {
        return errors.New("RPC client is nil")
    }

    if ctx == nil {
        return errors.New("RPC call context cannot be nil")
    }

    replyValue := reflect.ValueOf(reply)

    if !replyValue.IsValid() ||
        replyValue.Kind() != reflect.Ptr ||
        replyValue.IsNil() {
        return ErrInvalidReply
    }

    select {
    case c.callGate <- struct{}{}:
        defer func() {
            <-c.callGate
        }()

    case <-ctx.Done():
        return ctx.Err()
    }

    if err := ctx.Err(); err != nil {
        return err
    }

    if c.brokenErr != nil {
        return fmt.Errorf(
            "%w: %v",
            ErrClientUnusable,
            c.brokenErr,
        )
    }

    var deadline time.Time

    if ctxDeadline, ok := ctx.Deadline(); ok {
        deadline = ctxDeadline
    }

    if err := c.conn.SetDeadline(deadline); err != nil {
        c.markBroken(err)

        return fmt.Errorf(
            "set RPC connection deadline: %w",
            err,
        )
    }

    cancelDone := make(chan struct{})

    stopCancellation := context.AfterFunc(ctx, func() {
        _ = c.conn.SetDeadline(time.Now())
        close(cancelDone)
    })

    defer func() {
        if !stopCancellation() {
            <-cancelDone
        }

      
        if err := c.conn.SetDeadline(time.Time{}); err != nil {
            c.markBroken(err)
        }
    }()

    err := c.callLocked(
        ctx,
        method,
        args,
        replyValue,
    )

    return err
}


func (c *Client) callLocked(
    ctx context.Context,
    method string,
    args any,
    replyValue reflect.Value,
) (error) {
    if err := ctx.Err(); err != nil {
        return err
    }

   
    requestID := c.nextRequestID.Add(1)

    if requestID == 0 {
        c.markBroken(ErrRequestIDExhausted)
        return ErrRequestIDExhausted
    }

    
    params, err := json.Marshal(args)
    if err != nil {
        return fmt.Errorf(
            "marshal RPC arguments: %w",
            err,
        )
    }

    request := protocol.Request{
        ID:     requestID,
        Method: method,
        Params: params,
    }

    requestPayload, err := protocol.EncodeRequest(request)
    if err != nil {
        return fmt.Errorf(
            "encode RPC request: %w",
            err,
        )
    }

    
    if err := ctx.Err(); err != nil {
        return err
    }

   
    if err := framing.WriteFrame(c.conn, requestPayload); err != nil {
        if ctx.Err() != nil {
            c.markBroken(ctx.Err())
            return ctx.Err()
        }

        c.markBroken(err)

        return fmt.Errorf(
            "write RPC request: %w",
            err,
        )
    }

    if err := ctx.Err(); err != nil {
        c.markBroken(err)
        return err
    }


    responsePayload, err := framing.ReadFrame(c.conn)
    if err != nil {
        if ctx.Err() != nil {
            c.markBroken(ctx.Err())
            return ctx.Err()
        }

        c.markBroken(err)

        return fmt.Errorf(
            "read RPC response: %w",
            err,
        )
    }

    if err := ctx.Err(); err != nil {
        return err
    }
    response, err := protocol.DecodeResponse(responsePayload)
    if err != nil {
        c.markBroken(err)

        return fmt.Errorf(
            "decode RPC response: %w",
            err,
        )
    }

    if response.ID != requestID {
        err := fmt.Errorf(
            "RPC response ID mismatch: expected %d, received %d",
            requestID,
            response.ID,
        )

        c.markBroken(err)
        return err
    }


    if response.Error != nil {
        return &RemoteError{
            Code:    response.Error.Code,
            Message: response.Error.Message,
        }
    }

  
    replyType := replyValue.Type().Elem()
    temporaryReply := reflect.New(replyType)

    if err := json.Unmarshal(
        response.Result,
        temporaryReply.Interface(),
    ); err != nil {
        return fmt.Errorf(
            "decode RPC result: %w",
            err,
        )
    }

    replyValue.Elem().Set(temporaryReply.Elem())

    return nil
}


func (c *Client) markBroken(cause error) {
    if c.brokenErr != nil {
        return
    }

    c.brokenErr = cause

    c.closeOnce.Do(func() {
        c.closeErr = c.conn.Close()
    })
}
