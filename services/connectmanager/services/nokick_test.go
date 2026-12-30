package services

import (
	"fmt"
	"testing"

	"im-server/commons/errs"
	"im-server/services/commonservices"
	"im-server/services/connectmanager/server/codec"
	"im-server/services/connectmanager/server/imcontext"
)

func TestNoKickAdmission(t *testing.T) {
	for _, tc := range []struct {
		platform         commonservices.Platform
		inactive, reject bool
	}{
		{commonservices.Platform_IOS, false, true},
		{commonservices.Platform_Android, false, true},
		{commonservices.Platform_Harmony, false, true},
		{commonservices.Platform_PC, false, false},
		{commonservices.Platform_Web, false, false},
		{commonservices.Platform_IOS, true, false},
	} {
		t.Run(string(tc.platform), func(t *testing.T) {
			app := t.Name()
			old := newFakeWsContextWithDevice(app, "user", "old", "device", string(tc.platform))
			old.active = !tc.inactive
			putInContextCacheForTest(old)
			defer RemoveFromContextCache(old)
			if tc.inactive {
				key := getUserIdentifier(app, "user")
				lock := GetLock(key)
				lock.Lock()
				defer lock.Unlock()
				if hasActiveMobileLocked(key, "new", "other") {
					t.Fatal("inactive device must not block a new login")
				}
				return
			}
			incoming := newFakeWsContextWithDevice(app, "user", "new", "other", string(commonservices.Platform_Android))
			defer RemoveFromContextCache(incoming)
			before := GetOnlineConnectMetrics()
			code := admitConnection(incoming, true, true)
			if tc.reject {
				if code != errs.IMErrorCode_CONNECT_MOBILE_ALREADY_ONLINE || imcontext.CheckConnected(incoming) || GetConnectCtxBySession("new") != nil || GetOnlineConnectMetrics() != before {
					t.Fatalf("rejected login changed connection state, code=%d", code)
				}
				if !old.IsActive() || GetConnectCtxBySession("old") != old {
					t.Fatal("existing mobile session lost")
				}
				imcontext.SetContextAttr(incoming, imcontext.StateKey_DeviceID, "device")
				// A legacy client omits noKick and still follows the app's normal policy.
				code = admitConnection(incoming, (&codec.ConnectMsgBody{}).GetNoKick(), true)
			}
			if code != errs.IMErrorCode_SUCCESS || !imcontext.CheckConnected(incoming) || GetConnectCtxBySession("new") != incoming {
				t.Fatalf("login should succeed, code=%d", code)
			}
		})
	}
}

func TestNoKickReconnect(t *testing.T) {
	for _, tc := range []struct {
		name, device string
		other        bool
		want         errs.IMErrorCode
	}{
		{"same device", "A", false, errs.IMErrorCode_SUCCESS},
		{"another device also online", "A", true, errs.IMErrorCode_CONNECT_MOBILE_ALREADY_ONLINE},
		{"empty IDs", "", false, errs.IMErrorCode_CONNECT_MOBILE_ALREADY_ONLINE},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := t.Name()
			commonservices.SetAppInfoForTest(app, &commonservices.AppInfo{KickMode: 0})
			old := newFakeWsContextWithDevice(app, "user", "old", tc.device, string(commonservices.Platform_IOS))
			putInContextCacheForTest(old)
			defer RemoveFromContextCache(old)
			if tc.other {
				other := newFakeWsContextWithDevice(app, "user", "other", "B", string(commonservices.Platform_Android))
				putInContextCacheForTest(other)
				defer RemoveFromContextCache(other)
			}
			incoming := newFakeWsContextWithDevice(app, "user", "new", tc.device, string(commonservices.Platform_IOS))
			defer RemoveFromContextCache(incoming)
			if got := TryPutInContextCache(incoming, true); got != tc.want {
				t.Fatalf("code=%d, want %d", got, tc.want)
			}
			if GetConnectCtxBySession("old") != old || !old.IsActive() {
				t.Fatal("old session was evicted")
			}
		})
	}
}

func TestNoKickIgnoredWhenMultipleMobileLoginsAllowed(t *testing.T) {
	app := t.Name()
	old := newFakeWsContextWithDevice(app, "user", "ios-session", "phone1", string(commonservices.Platform_IOS))
	incoming := newFakeWsContextWithDevice(app, "user", "android-session", "phone2", string(commonservices.Platform_Android))
	putInContextCacheForTest(old)
	defer RemoveFromContextCache(old)
	defer RemoveFromContextCache(incoming)
	if code := admitConnection(incoming, true, false); code != errs.IMErrorCode_SUCCESS {
		t.Fatalf("multi-device login rejected: %d", code)
	}
	if !old.IsActive() || !imcontext.CheckConnected(incoming) || GetConnectCountByUser(app, "user") != 2 {
		t.Fatal("both mobile sessions should remain online")
	}
}

func TestNoKickConcurrentLogin(t *testing.T) {
	app := t.Name()
	start := make(chan struct{})
	results := make(chan errs.IMErrorCode, 16)
	for i := 0; i < cap(results); i++ {
		id := fmt.Sprintf("mobile-%d", i)
		ctx := newFakeWsContextWithDevice(app, "user", id, id, string(commonservices.Platform_Android))
		defer RemoveFromContextCache(ctx)
		go func() {
			<-start
			results <- admitConnection(ctx, true, true)
		}()
	}
	close(start)
	successes := 0
	for i := 0; i < cap(results); i++ {
		switch code := <-results; code {
		case errs.IMErrorCode_SUCCESS:
			successes++
		case errs.IMErrorCode_CONNECT_MOBILE_ALREADY_ONLINE:
		default:
			t.Errorf("unexpected login code %d", code)
		}
	}
	if successes != 1 || GetConnectCountByUser(app, "user") != 1 {
		t.Fatalf("expected one active login, successes=%d", successes)
	}
}
