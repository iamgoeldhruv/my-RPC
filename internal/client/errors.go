
package client

import "fmt"

type RemoteError struct {
    Code    int
    Message string
}

func (e *RemoteError) Error() string {
    return fmt.Sprintf(
        "RPC remote error (code %d): %s",
        e.Code,
        e.Message,
    )
}
