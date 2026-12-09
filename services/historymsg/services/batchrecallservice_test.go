package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"im-server/commons/bases"
	"im-server/commons/errs"
	"im-server/commons/logs"
	"im-server/commons/pbdefines/pbobjs"
	"im-server/commons/tools"
	serviceLogs "im-server/services/commonservices/logs"
	"im-server/services/commonservices/msgdefines"
	"im-server/services/historymsg/storages/models"
)

func TestBatchRecallDispatch(t *testing.T) {
	ctx := context.WithValue(context.Background(), bases.CtxKey_IsFromApi, true)
	ctx = context.WithValue(ctx, bases.CtxKey_AppKey, "app")
	ctx = bases.SetRequesterId2Ctx(ctx, "operator")
	for _, channel := range []pbobjs.ChannelType{pbobjs.ChannelType_Private, pbobjs.ChannelType_Group} {
		req := &pbobjs.BatchRecallMsgReq{ChannelType: channel, TargetId: "target", SenderId: "author", SubChannel: "sub", BeginTime: 17, EndTime: 18}
		for _, result := range []errs.IMErrorCode{errs.IMErrorCode_SUCCESS, errs.IMErrorCode_MSG_DEFAULT} {
			sent, started := false, false
			code := batchRecallMsg(ctx, req, func(_ context.Context, from, target string, typ pbobjs.ChannelType, msg *pbobjs.UpMsg) errs.IMErrorCode {
				if from != "operator" || target != "target" || typ != channel || msg.MsgType != "jg:recallcustom" || msg.Flags != msgdefines.SetCmdMsg(0) || msg.SubChannel != "sub" {
					t.Fatalf("unexpected command %v", msg)
				}
				var content struct {
					SenderId    string             `json:"sender_id"`
					Begin       int64              `json:"begin"`
					End         int64              `json:"end"`
					ChannelType pbobjs.ChannelType `json:"channel_type"`
				}
				if err := json.Unmarshal(msg.MsgContent, &content); err != nil || content.SenderId != "author" || content.Begin != 17 || content.End != 18 || content.ChannelType != channel {
					t.Fatalf("unexpected content %s", msg.MsgContent)
				}
				sent = true
				return result
			}, func(s models.RecallScope) {
				wantConver := "target"
				if channel == pbobjs.ChannelType_Private {
					wantConver = "operator:target"
				}
				if !sent || !reflect.DeepEqual(s, models.RecallScope{AppKey: "app", ConverId: wantConver, SenderId: "author", SubChannel: "sub", Begin: 17, End: 18, ChannelType: channel}) {
					t.Fatalf("unexpected worker scope %+v", s)
				}
				started = true
			})
			if code != result || !sent || started != (result == errs.IMErrorCode_SUCCESS) {
				t.Fatalf("code=%v sent=%v started=%v", code, sent, started)
			}
		}
	}
}

type recallPageTestStore struct {
	rows               []models.RecallRow
	failFirstWrite     bool
	confirmedOnFailure []string
	cursors            []string
	batches            [][]models.RecallRow
}

func (s *recallPageTestStore) Page(_ context.Context, _ models.RecallScope, before *models.RecallRow, limit int) ([]models.RecallRow, error) {
	if before != nil {
		s.cursors = append(s.cursors, before.MsgId)
	}
	size := min(limit, len(s.rows))
	page := s.rows[:size]
	s.rows = s.rows[size:]
	return page, nil
}

func (s *recallPageTestStore) Replace(_ context.Context, _ models.RecallScope, rows []models.RecallRow) ([]string, error) {
	s.batches = append(s.batches, rows)
	if s.failFirstWrite && len(s.batches) == 1 {
		return s.confirmedOnFailure, errors.New("first page write failed")
	}
	var ids []string
	for _, row := range rows {
		ids = append(ids, row.MsgId)
	}
	return ids, nil
}

func TestBatchRecallContinuesAfterFailedPageAndInvalidBody(t *testing.T) {
	if logs.GetErrorLogger() == nil {
		logs.InitLogs()
	}
	original, err := tools.PbMarshal(&pbobjs.DownMsg{TargetId: "peer", MsgContent: []byte("original"), SearchText: "original", ReferMsg: &pbobjs.DownMsg{MsgId: "refer"}, ToUserIds: []string{"u"}, DestroyTime: 200})
	if err != nil {
		t.Fatal(err)
	}
	page := make([]models.RecallRow, batchRecallPageSize)
	for i := range page {
		page[i] = models.RecallRow{MsgId: fmt.Sprintf("p%d", len(page)-i), SendTime: 99, MsgBody: original}
	}
	page[len(page)-1].MsgBody = []byte{0xff}
	store := &recallPageTestStore{rows: append(page, models.RecallRow{MsgId: "older", SendTime: 98, MsgSeqNo: 34, MsgBody: original}), failFirstWrite: true}
	replaceRecallHistory(context.Background(), models.RecallScope{ChannelType: pbobjs.ChannelType_Private, SenderId: "author", SubChannel: "sub"}, store)
	if len(store.batches) != 2 || len(store.batches[0]) != batchRecallPageSize-1 || len(store.cursors) != 1 || store.cursors[0] != "p1" {
		t.Fatalf("batches=%d cursors=%v", len(store.batches), store.cursors)
	}
	var marker pbobjs.DownMsg
	if err := tools.PbUnMarshal(store.batches[1][0].Replacement, &marker); err != nil {
		t.Fatal(err)
	}
	var content RecallMsgContent
	if err := json.Unmarshal(marker.MsgContent, &content); err != nil {
		t.Fatal(err)
	}
	if marker.MsgType != "jg:recallinfo" || marker.MsgId != "older" || marker.MsgTime != 98 || marker.MsgSeqNo != 34 || marker.SenderId != "author" || marker.TargetId != "peer" || marker.SubChannel != "sub" || marker.DestroyTime != 200 || len(marker.ToUserIds) != 1 || marker.ReferMsg != nil || marker.SearchText != "" || content.MsgId != "older" || content.MsgTime != 98 {
		t.Fatalf("invalid recall marker %v", &marker)
	}
}

func TestBatchRecallRequestLimit(t *testing.T) {
	for _, count := range []int{0, 999, 1000, 1001} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			store := &recallPageTestStore{}
			for i := count; i > 0; i-- {
				store.rows = append(store.rows, models.RecallRow{MsgId: fmt.Sprint(i), SendTime: int64(i)})
			}
			replaceRecallHistory(context.Background(), models.RecallScope{ChannelType: pbobjs.ChannelType_Private}, store)
			got := 0
			for _, batch := range store.batches {
				if len(batch) > 100 {
					t.Fatalf("batch size %d", len(batch))
				}
				for _, row := range batch {
					if row.SendTime != int64(count-got) {
						t.Fatalf("unexpected row %v at %d", row.MsgId, got)
					}
					got++
				}
			}
			if got != min(count, 1000) || len(store.rows) != count-got {
				t.Fatalf("input %d, attempted %d, unread %d", count, got, len(store.rows))
			}
			if count >= 1000 && len(store.cursors) != 9 {
				t.Fatalf("requested %d pages", len(store.cursors)+1)
			}
		})
	}
}

func TestBatchRecallLimitAcrossDivergentReplicas(t *testing.T) {
	if logs.GetErrorLogger() == nil {
		logs.InitLogs()
	}
	legacy, split := &recallPageTestStore{failFirstWrite: true}, &recallPageTestStore{}
	// Each store alone contains over 1000 candidates. Every third message
	// occurs in both stores, and the cutoff splits a timestamp.
	const total = 1800
	for i := total; i > 0; i-- {
		row := models.RecallRow{MsgId: fmt.Sprintf("%04d", i), SendTime: int64(i / 11)}
		if i == total {
			row.MsgBody = []byte{0xff}
		}
		if i%3 != 1 {
			legacy.rows = append(legacy.rows, row)
		}
		if i%3 != 2 {
			split.rows = append(split.rows, row)
		}
	}
	replaceRecallHistory(context.Background(), models.RecallScope{ChannelType: pbobjs.ChannelType_Private}, legacy, split)
	for index, store := range []*recallPageTestStore{legacy, split} {
		var got []string
		for _, batch := range store.batches {
			if len(batch) > 100 {
				t.Fatalf("batch size %d", len(batch))
			}
			for _, row := range batch {
				got = append(got, row.MsgId)
			}
		}
		var want []string
		for i := total - 1; i > total-1000; i-- { // The invalid newest row still consumed its slot.
			if i%3 != index+1 {
				want = append(want, fmt.Sprintf("%04d", i))
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("store %d: got %d attempts, want the newest %d in order", index, len(got), len(want))
		}
	}
}

func TestBatchRecallRejectsInvalidRequestsBeforeDispatch(t *testing.T) {
	ctx := context.WithValue(context.Background(), bases.CtxKey_AppKey, "app")
	ctx = bases.SetRequesterId2Ctx(ctx, "operator")
	req := &pbobjs.BatchRecallMsgReq{TargetId: "group", SenderId: "sender", ChannelType: pbobjs.ChannelType_Group, BeginTime: 10, EndTime: 10}
	if code := batchRecallMsg(ctx, req, nil, nil); code != errs.IMErrorCode_MSG_NO_Permission {
		t.Fatalf("non-API request got %v", code)
	}
	ctx = context.WithValue(ctx, bases.CtxKey_IsFromApi, true)
	for _, req := range []*pbobjs.BatchRecallMsgReq{
		nil,
		{TargetId: "group", ChannelType: pbobjs.ChannelType_Group},
		{TargetId: "group", SenderId: "sender", ChannelType: pbobjs.ChannelType_Chatroom},
		{TargetId: "group", SenderId: "sender", ChannelType: pbobjs.ChannelType_Group, BeginTime: 10, EndTime: 9},
	} {
		if code := batchRecallMsg(ctx, req, nil, nil); code != errs.IMErrorCode_MSG_PARAM_ILLEGAL {
			t.Fatalf("invalid request %v got %v", req, code)
		}
	}
}

func TestPartialGroupRecallCleansOnlyConfirmedMentions(t *testing.T) {
	if logs.GetErrorLogger() == nil {
		logs.InitLogs()
	}
	store := &recallPageTestStore{failFirstWrite: true, confirmedOnFailure: []string{"ok"}}
	ctx := context.Background()
	var cleaned []string
	writeRecallBatch(ctx, models.RecallScope{AppKey: "app", ChannelType: pbobjs.ChannelType_Group}, store, []models.RecallRow{{MsgId: "failed"}, {MsgId: "ok"}}, serviceLogs.WithContext(ctx), func(app string, ids []string) error {
		if app != "app" {
			t.Fatalf("unexpected app %q", app)
		}
		cleaned = append(cleaned, ids...)
		return nil
	})
	if !slices.Equal(cleaned, []string{"ok"}) {
		t.Fatalf("cleaned %v", cleaned)
	}
}

func TestBatchRecallDispatchByID(t *testing.T) {
	ctx := context.WithValue(context.Background(), bases.CtxKey_IsFromApi, true)
	ctx = context.WithValue(ctx, bases.CtxKey_AppKey, "app")
	ctx = bases.SetRequesterId2Ctx(ctx, "op")
	for _, sender := range []string{"", "ignored"} {
		req := &pbobjs.BatchRecallMsgReq{ChannelType: pbobjs.ChannelType_Group, TargetId: "group", SubChannel: "sub", MsgIds: []string{"a", "b", "a"}, SenderId: sender, BeginTime: 99, EndTime: -10}
		var sent, started bool
		code := batchRecallMsg(ctx, req, func(_ context.Context, _, _ string, _ pbobjs.ChannelType, msg *pbobjs.UpMsg) errs.IMErrorCode {
			if msg.MsgType != "jg:recallcustom" || msg.SubChannel != "sub" || string(msg.MsgContent) != `{"msg_ids":["a","b"],"channel_type":2}` {
				t.Fatalf("wrong ID command %v", msg)
			}
			sent = true
			return errs.IMErrorCode_SUCCESS
		}, func(s models.RecallScope) {
			if !sent || s.ConverId != "group" || s.AppKey != "app" || s.SubChannel != "sub" || s.SenderId != "" || s.Begin != 0 || s.End != 0 || !slices.Equal(s.MsgIds, []string{"a", "b"}) {
				t.Fatalf("unexpected scope %+v", s)
			}
			started = true
			for _, author := range []string{"alice", "bob"} {
				body, err := recallHistoryBody(s, models.RecallRow{MsgId: "m", SenderId: author})
				var msg pbobjs.DownMsg
				if err != nil || tools.PbUnMarshal(body, &msg) != nil || msg.SenderId != author {
					t.Fatalf("recall lost sender %s", author)
				}
			}
		})
		if code != errs.IMErrorCode_SUCCESS || !started {
			t.Fatalf("code %v started=%v", code, started)
		}
		req.MsgIds = []string{"a", ""}
		if code := batchRecallMsg(ctx, req, nil, nil); code != errs.IMErrorCode_MSG_PARAM_ILLEGAL {
			t.Fatalf("empty ID: %v", code)
		}
	}
}

func TestBatchRecallIDInputLimit(t *testing.T) {
	ctx := context.WithValue(context.Background(), bases.CtxKey_IsFromApi, true)
	ctx = context.WithValue(ctx, bases.CtxKey_AppKey, "app")
	ctx = bases.SetRequesterId2Ctx(ctx, "op")
	const total = 100
	req := &pbobjs.BatchRecallMsgReq{ChannelType: pbobjs.ChannelType_Private, TargetId: "peer"}
	store := &recallPageTestStore{}
	for i := 1; i <= total; i++ {
		req.MsgIds = append(req.MsgIds, fmt.Sprint(i))
		store.rows = append(store.rows, models.RecallRow{MsgId: fmt.Sprint(total - i + 1), SendTime: int64(total - i + 1), SenderId: "peer"})
	}
	code := batchRecallMsg(ctx, req, func(_ context.Context, _, _ string, _ pbobjs.ChannelType, msg *pbobjs.UpMsg) errs.IMErrorCode {
		var cmd struct {
			MsgIDs      []string           `json:"msg_ids"`
			ChannelType pbobjs.ChannelType `json:"channel_type"`
		}
		if err := json.Unmarshal(msg.MsgContent, &cmd); err != nil || !slices.Equal(cmd.MsgIDs, req.MsgIds) || cmd.ChannelType != pbobjs.ChannelType_Private {
			t.Fatalf("invalid command: IDs=%d channel_type=%v, err=%v", len(cmd.MsgIDs), cmd.ChannelType, err)
		}
		return errs.IMErrorCode_SUCCESS
	}, func(s models.RecallScope) {
		if !slices.Equal(s.MsgIds, req.MsgIds) {
			t.Fatal("worker truncated the selection before querying history")
		}
		replaceRecallHistory(ctx, s, store)
	})
	if code != errs.IMErrorCode_SUCCESS || len(store.rows) != 0 {
		t.Fatalf("code=%v remaining=%v", code, store.rows)
	}
	// A duplicate still counts as an input element. Rejection precedes dispatch.
	req.MsgIds = append(req.MsgIds, req.MsgIds[0])
	if code := batchRecallMsg(ctx, req, nil, nil); code != errs.IMErrorCode_MSG_PARAM_ILLEGAL {
		t.Fatalf("101 IDs with a duplicate: got %v", code)
	}

}
