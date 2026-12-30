package services

import (
	"context"
	"testing"

	"im-server/commons/bases"
	"im-server/commons/errs"
	"im-server/commons/pbdefines/pbobjs"
)

func TestSyncMessagesRejectsInvalidIdentity(t *testing.T) {
	for _, tc := range []struct{ app, requester, target string }{
		{"app", "self", "other"}, {"app", "", "other"}, {"app", "", ""},
		{"app", "self", ""}, {"", "self", "self"},
	} {
		ctx := context.WithValue(context.Background(), bases.CtxKey_AppKey, tc.app)
		ctx = bases.SetRequesterId2Ctx(ctx, tc.requester)
		ctx = context.WithValue(ctx, bases.CtxKey_TargetId, tc.target)
		code, result := SyncMessages(ctx, &pbobjs.SyncMsgReq{ContainsSendBox: true})
		if code != errs.IMErrorCode_MSG_PARAM_ILLEGAL || result == nil || len(result.Msgs) != 0 {
			t.Errorf("%+v: expected error and empty response, got code %v, result %v", tc, code, result)
		}
	}
}
