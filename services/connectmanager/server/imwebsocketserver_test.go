package server

import (
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"im-server/commons/errs"
	"im-server/commons/tools"
	"im-server/services/connectmanager/server/codec"
	"im-server/services/connectmanager/server/imcontext"
)

func TestImWebsocketChildStopConcurrentSafe(t *testing.T) {
	child := &ImWebsocketChild{stopChan: make(chan struct{})}
	child.isActive.Store(true)

	const goroutines = 100
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			child.Stop()
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("concurrent Stop calls did not return")
	}
	if child.isActive.Load() {
		t.Fatal("child is still active after Stop")
	}
	select {
	case <-child.stopChan:
	default:
		t.Fatal("stop channel was not closed")
	}

	child.Stop()
}

func TestWsHandleContextIsActiveHandlesNilChild(t *testing.T) {
	ctx := &WsHandleContextImpl{}
	if ctx.IsActive() {
		t.Fatal("context without a child must be inactive")
	}
}

func TestWsHandleContextWriteSkipsInactiveConnection(t *testing.T) {
	child := &ImWebsocketChild{stopChan: make(chan struct{})}
	ctx := &WsHandleContextImpl{wsChild: child}

	// The inactive check must happen before message conversion, locking, or
	// dereferencing the connection.
	ctx.Write(nil)
}

type failingIMSocket struct {
	imSocket
	first                    []byte
	entered, release, closed chan struct{}
	err                      error
	writes                   atomic.Int32
}

func (s *failingIMSocket) SetPongHandler(func(string) error) {}
func (s *failingIMSocket) SetReadDeadline(time.Time) error   { return nil }
func (s *failingIMSocket) SetWriteDeadline(time.Time) error  { return nil }
func (s *failingIMSocket) ReadMessage() (int, []byte, error) {
	if s.first != nil {
		b := s.first
		s.first = nil
		return 2, b, nil
	}
	<-s.closed
	return 0, nil, net.ErrClosed
}
func (s *failingIMSocket) WriteMessage(int, []byte) error {
	if s.writes.Add(1) == 1 {
		close(s.entered)
	}
	<-s.release
	return s.err
}
func (s *failingIMSocket) Close() error { close(s.closed); return nil }

func (s *failingIMSocket) WriteControl(int, []byte, time.Time) error {
	s.writes.Add(1)
	return s.err
}

func TestPingFailureStopsSocketOnce(t *testing.T) {
	s := &failingIMSocket{closed: make(chan struct{}), err: errors.New("ping failed")}
	child := &ImWebsocketChild{wsConn: s, stopChan: make(chan struct{})}
	child.isActive.Store(true)
	if child.writePing() || child.writePing() || child.isActive.Load() || s.writes.Load() != 1 {
		t.Fatal("failed ping should stop all subsequent writes")
	}
	child.stopWithCause(errs.IMErrorCode_CONNECT_CLOSE_NET_ERR, net.ErrClosed)
	if child.closeCode != errs.IMErrorCode_CONNECT_CLOSE_HEARTBEAT_TIMEOUT || child.closeErr != s.err {
		t.Fatal("reader replaced the original heartbeat failure")
	}
}

type transportListener struct {
	ImListener
	ready     chan imcontext.WsHandleContext
	onFailure func(imcontext.WsHandleContext, errs.IMErrorCode, error)
}

func (l *transportListener) Connected(_ *codec.ConnectMsgBody, ctx imcontext.WsHandleContext) {
	l.ready <- ctx
}
func (l *transportListener) ExceptionCaught(ctx imcontext.WsHandleContext, code errs.IMErrorCode, err error) {
	l.onFailure(ctx, code, err)
}

func TestWriteFailureStopsQueuedWritesAndPreservesFirstCause(t *testing.T) {
	for _, graceful := range []bool{false, true} {
		name := "write failure"
		if graceful {
			name = "explicit close during write"
		}
		t.Run(name, func(t *testing.T) {
			frame, err := tools.PbMarshal(&codec.ImWebsocketMsg{Cmd: int32(codec.Cmd_Connect), Testof: &codec.ImWebsocketMsg_ConnectMsgBody{ConnectMsgBody: &codec.ConnectMsgBody{}}})
			if err != nil {
				t.Fatal(err)
			}
			s := &failingIMSocket{first: frame, entered: make(chan struct{}), release: make(chan struct{}), closed: make(chan struct{}), err: errors.New("broken pipe")}
			var callbacks atomic.Int32
			l := &transportListener{ready: make(chan imcontext.WsHandleContext, 1), onFailure: func(ctx imcontext.WsHandleContext, code errs.IMErrorCode, err error) {
				callbacks.Add(1)
				if code != errs.IMErrorCode_CONNECT_CLOSE_NET_ERR || !errors.Is(err, s.err) || ctx.IsActive() {
					t.Errorf("unexpected disconnect: %v %v active=%v", code, err, ctx.IsActive())
				}
				ctx.Close(nil) // cleanup can reenter Close without deadlocking
			}}
			child := &ImWebsocketChild{wsConn: s, stopChan: make(chan struct{}), messageListener: l}
			child.isActive.Store(true)
			readerDone := make(chan struct{})
			go func() { defer close(readerDone); child.startWsListener("", "", "") }()
			var ctx imcontext.WsHandleContext
			select {
			case ctx = <-l.ready:
			case <-time.After(2 * time.Second):
				t.Fatal("reader not ready")
			}
			var writers sync.WaitGroup
			for i := 0; i < 32; i++ {
				writers.Add(1)
				go func() { defer writers.Done(); ctx.Write(codec.NewPingMessage()) }()
			}
			select {
			case <-s.entered:
			case <-time.After(2 * time.Second):
				t.Fatal("writer not ready")
			}
			if graceful {
				ctx.Close(nil)
			}
			close(s.release)
			select {
			case <-readerDone:
			case <-time.After(2 * time.Second):
				t.Fatal("read loop did not finish")
			}
			writers.Wait()
			ctx.Write(codec.NewPingMessage())
			want := int32(1)
			if graceful {
				want = 0
			}
			if s.writes.Load() != 1 || callbacks.Load() != want || ctx.IsActive() {
				t.Fatalf("writes=%d callbacks=%d active=%v", s.writes.Load(), callbacks.Load(), ctx.IsActive())
			}
		})
	}
}
