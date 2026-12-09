package apis

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"

	"google.golang.org/protobuf/proto"
	"im-server/commons/pbdefines/pbobjs"
	"im-server/services/apigateway/models"
)

func TestBatchRecallPayload(t *testing.T) {
	const now = 555
	for _, tc := range []struct {
		name, fields string
		valid, byID  bool
	}{
		{"ids alone", `"msg_ids":["m"]`, true, true},
		{"ids override sender and invalid window", `"msg_ids":["m"],"sender_id":"other","begin":-1,"end":-2`, true, true},
		{"empty list", `"msg_ids":[],"sender_id":"s"`, false, false},
		{"empty id", `"msg_ids":[""]`, false, false},
		{"missing range sender", `"begin":0`, false, false},
		{"range default end", `"sender_id":"s","begin":42`, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var input models.BatchRecallHisMsgsReq
			if err := json.Unmarshal([]byte(`{"from_id":"op","target_id":"group","sub_channel":"sub","channel_type":2,`+tc.fields+"}"), &input); err != nil {
				t.Fatal(err)
			}
			payload := batchRecallPayload(input, now)
			if !tc.valid {
				if payload != nil {
					t.Fatalf("unexpected payload %v", payload)
				}
				return
			}
			want := &pbobjs.BatchRecallMsgReq{ChannelType: pbobjs.ChannelType_Group, TargetId: "group", SubChannel: "sub"}
			if tc.byID {
				want.MsgIds = []string{"m"}
			} else {
				want.SenderId = "s"
				want.BeginTime = 42
				want.EndTime = now
			}
			if !proto.Equal(payload, want) {
				t.Fatalf("got %v, want %v", payload, want)
			}
		})
	}
}

func TestBatchRecallNullIDsCannotFallBackToRange(t *testing.T) {
	var req models.BatchRecallHisMsgsReq
	if err := json.Unmarshal([]byte(`{"msg_ids":null,"sender_id":"author"}`), &req); err == nil {
		t.Fatal("accepted null ID selector")
	}
}

func TestBatchRecallPayloadIDLimit(t *testing.T) {
	req := models.BatchRecallHisMsgsReq{FromId: "op", TargetId: "group", ChannelType: int32(pbobjs.ChannelType_Group), SenderId: "author", EndTime: 1}
	for i := 0; i < 100; i++ {
		req.MsgIds = append(req.MsgIds, strconv.Itoa(i))
	}
	if payload := batchRecallPayload(req, 1); payload == nil || !slices.Equal(payload.MsgIds, req.MsgIds) {
		t.Fatal("expected all 100 IDs to be forwarded")
	}
	req.MsgIds = append(req.MsgIds, req.MsgIds[0])
	if payload := batchRecallPayload(req, 1); payload != nil {
		t.Fatalf("accepted 101 entries: %v", payload)
	}
}
