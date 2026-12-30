package server

import (
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"im-server/commons/errs"
	"im-server/commons/logs"
	"im-server/commons/pbdefines/pbobjs"
	"im-server/services/commonservices"
	"im-server/services/connectmanager/server/codec"
	"im-server/services/connectmanager/server/imcontext"
	"im-server/services/connectmanager/services"
)

type disconnectTestCtx struct {
	imcontext.WsHandleContext
	attrs   imcontext.Attachment
	claimed atomic.Bool
	write   func(interface{})
	closed  chan error
}

func (c *disconnectTestCtx) TryClaimDisconnect() bool             { return c.claimed.CompareAndSwap(false, true) }
func (c *disconnectTestCtx) Attachment() imcontext.Attachment     { return c.attrs }
func (c *disconnectTestCtx) SetAttachment(a imcontext.Attachment) { c.attrs = a }
func (c *disconnectTestCtx) Write(msg interface{})                { c.write(msg) }
func (c *disconnectTestCtx) Close(err error)                      { c.closed <- err }

func newDisconnectTestCtx(t *testing.T, session string) *disconnectTestCtx {
	c := &disconnectTestCtx{closed: make(chan error, 2)}
	imcontext.SetContextAttr(c, imcontext.StateKey_Appkey, t.Name())
	imcontext.SetContextAttr(c, imcontext.StateKey_UserID, "user")
	imcontext.SetContextAttr(c, imcontext.StateKey_ConnectSession, session)
	imcontext.SetContextAttr(c, imcontext.StateKey_Platform, "Android")
	imcontext.SetContextAttr(c, imcontext.StateKey_DeviceID, session)
	commonservices.SetAppInfoForTest(t.Name(), &commonservices.AppInfo{KickMode: 0})
	services.PutInContextCache(c)
	t.Cleanup(func() { services.RemoveFromContextCache(c) })
	return c
}

func quietDisconnectTestLogs(t *testing.T) {
	if logs.GetInfoLogger() == nil {
		logs.InitLogs()
	}
	logger := logs.GetInfoLogger()
	out := logger.Out
	logger.SetOutput(io.Discard)
	t.Cleanup(func() { logger.SetOutput(out) })
}

func TestKickClaimsBeforeDisconnectWrite(t *testing.T) {
	quietDisconnectTestLogs(t)
	c := newDisconnectTestCtx(t, "old")
	code := errs.IMErrorCode_CONNECT_USER_BLOCK
	writes := 0
	c.write = func(msg interface{}) {
		writes++
		body := msg.(*codec.DisconnectMessage).MsgBody
		if body.Code != int32(code) || body.Ext != "reason" || !c.claimed.Load() {
			t.Errorf("kick write: code=%v ext=%q claimed=%v", body.Code, body.Ext, c.claimed.Load())
		}
		if services.GetConnectCtxBySession("old") != nil || services.GetConnectCountByUser(t.Name(), "user") != 0 {
			t.Error("kick did not evict the connection before the write")
		}
		// Mimic a synchronous transport failure during the disconnect frame.
		newDisconnectTestCtx(t, "old") // a later cleanup by session would evict this replacement
		new(ImListenerImpl).ExceptionCaught(c, errs.IMErrorCode_CONNECT_CLOSE_NET_ERR, errors.New("write failed"))
	}
	services.KickUser(imcontext.GetRpcContext(c), &pbobjs.KickUserReq{
		UserId: "user", Platforms: []string{"Android"}, DeviceIds: []string{"old"}, Ext: "reason",
	}, code)
	select {
	case <-c.closed:
	case <-time.After(time.Second):
		t.Fatal("kick owner did not close the connection")
	}
	if writes != 1 || services.GetConnectCtxBySession("old") == nil || services.GetConnectCountByUser(t.Name(), "user") != 1 {
		t.Fatalf("overlapping kick filters or exception repeated cleanup; writes=%d", writes)
	}
}

func TestLoginKickHonorsExistingDisconnectOwner(t *testing.T) {
	c := newDisconnectTestCtx(t, "old")
	c.TryClaimDisconnect() // client disconnect is about to remove this session
	newDisconnectTestCtx(t, "new")
	if services.GetConnectCtxBySession("old") != c || services.GetConnectCountByUser(t.Name(), "user") != 2 {
		t.Fatal("replacement login evicted a connection already claimed by another path")
	}
}

func TestDisconnectAndExceptionOnlyCleanUpOnce(t *testing.T) {
	quietDisconnectTestLogs(t)
	for _, first := range []string{"client", "exception"} {
		t.Run(first, func(t *testing.T) {
			c := newDisconnectTestCtx(t, "session")
			listener := new(ImListenerImpl)
			exception := func() { listener.ExceptionCaught(c, errs.IMErrorCode_CONNECT_CLOSE_NET_ERR, io.EOF) }
			if first == "client" {
				listener.Diconnected(&codec.DisconnectMsgBody{}, c)
			} else {
				exception()
			}
			if services.GetConnectCtxBySession("session") != nil || services.GetConnectCountByUser(t.Name(), "user") != 0 {
				t.Fatal("first disconnect did not remove the session")
			}
			replacement := newDisconnectTestCtx(t, "session")
			exception()
			listener.Diconnected(&codec.DisconnectMsgBody{Code: int32(errs.IMErrorCode_CONNECT_LOGOUT)}, c)
			if services.GetConnectCtxBySession("session") != replacement || services.GetConnectCountByUser(t.Name(), "user") != 1 {
				t.Fatal("late callback removed the replacement session")
			}
		})
	}
}
