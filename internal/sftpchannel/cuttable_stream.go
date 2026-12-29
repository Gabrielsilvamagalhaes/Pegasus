package sftpchannel

import (
	"io"
	"sync"
)

// cuttableStream can be closed while the server neither reads nor answers. SSH closes
// a channel only once the other side agrees, so a Read or a Write of the channel
// itself would go on for as long as the connection does.
//
// Its two goroutines copy between the channel and pipes. They end with the channel, at
// the latest when the connection of the session is closed.
type cuttableStream struct {
	fromServer *io.PipeReader
	toServer   *io.PipeWriter
	once       sync.Once
	// closed is closed by Close.
	closed chan struct{}

	mutex  sync.Mutex
	alarms map[*byteAlarm]struct{}
}

// byteAlarm rings once left bytes arrived.
type byteAlarm struct {
	left int64
	ring func()
}

func newCuttableStream(stream io.ReadWriteCloser) *cuttableStream {
	fromServer, arriving := io.Pipe()
	leaving, toServer := io.Pipe()
	go func() {
		_, err := io.Copy(arriving, stream)
		_ = arriving.CloseWithError(err) // without one the reader gets io.EOF
	}()
	go func() {
		_, err := io.Copy(stream, leaving)
		_ = leaving.CloseWithError(err)
		_ = stream.Close()
	}()
	return &cuttableStream{
		fromServer: fromServer, toServer: toServer,
		closed: make(chan struct{}), alarms: map[*byteAlarm]struct{}{},
	}
}

// Read implements io.Reader.
func (c *cuttableStream) Read(buffer []byte) (int, error) {
	count, err := c.fromServer.Read(buffer)
	c.count(int64(count))
	return count, err
}

// Write implements io.Writer.
func (c *cuttableStream) Write(data []byte) (int, error) { return c.toServer.Write(data) }

// Close implements io.Closer. It waits for nobody.
func (c *cuttableStream) Close() error {
	c.once.Do(func() {
		_ = c.toServer.Close()
		_ = c.fromServer.Close()
		close(c.closed)
	})
	return nil
}

func (c *cuttableStream) count(arrived int64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	for alarm := range c.alarms {
		alarm.left -= arrived
		if alarm.left <= 0 {
			delete(c.alarms, alarm)
			alarm.ring()
		}
	}
}

// callAfter has ring run once that many bytes arrived, unless forget is called first.
// ring may not block.
func (c *cuttableStream) callAfter(bytes int64, ring func()) (forget func()) {
	alarm := &byteAlarm{left: bytes, ring: ring}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.alarms[alarm] = struct{}{}
	return func() {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		delete(c.alarms, alarm)
	}
}
