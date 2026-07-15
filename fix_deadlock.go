package websocket

import (
    "net"
    "sync"
)

// Conn represents a WebSocket connection.
type Conn struct {
    conn    net.Conn
    mu      sync.Mutex
    closed  chan struct{}
    closing bool
}

// Close closes the connection.
// It immediately closes the underlying network connection
// to unblock any pending write operations.
func (c *Conn) Close() error {
    c.mu.Lock()
    defer c.mu.Unlock()

    if c.closing {
        return nil
    }

    c.closing = true

    // Close underlying connection first to unblock pending writes
    if c.conn != nil {
        c.conn.Close()
    }

    // Signal to goroutines
    close(c.closed)

    return nil
}

// WriteMessage writes a message to the connection.
func (c *Conn) WriteMessage(messageType int, data []byte) error {
    select {
    case <-c.closed:
        return ErrClosed
    default:
    }

    c.mu.Lock()
    defer c.mu.Unlock()

    // Write message
    // ... implementation
    return nil
}
