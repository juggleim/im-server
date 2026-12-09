package mongodbs

import (
	"context"
	"errors"
	"slices"
	"testing"

	"im-server/services/historymsg/storages/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/description"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
	"go.mongodb.org/mongo-driver/x/mongo/driver"
	"go.mongodb.org/mongo-driver/x/mongo/driver/drivertest"
	"go.mongodb.org/mongo-driver/x/mongo/driver/wiremessage"
)

// Use a channel-backed mock deployment to exercise Mongo commands without
// creating sockets or depending on the driver's integration-test module graph.
type recallMongoMock struct {
	*testing.T
	*drivertest.ChannelConn
	Coll   *mongo.Collection
	events []*event.CommandStartedEvent
}

func newRecallMongoMock(t *testing.T) *recallMongoMock {
	t.Helper()
	m := &recallMongoMock{T: t, ChannelConn: &drivertest.ChannelConn{
		ReadResp: make(chan []byte, 4), Written: make(chan []byte, 4), ReadErr: make(chan error),
		Desc: description.Server{Kind: description.Standalone, WireVersion: &description.VersionRange{Max: 17}, MaxBatchCount: 100000, MaxDocumentSize: 16777216, MaxMessageSize: 48000000},
	}}
	opts := options.Client().SetRetryReads(false).SetRetryWrites(false).SetMonitor(&event.CommandMonitor{
		Started: func(_ context.Context, e *event.CommandStartedEvent) { m.events = append(m.events, e) },
	})
	opts.Deployment = m
	client, err := mongo.Connect(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Disconnect(context.Background()) })
	m.Coll = client.Database("recall_test").Collection("history")
	return m
}

func (m *recallMongoMock) SelectServer(context.Context, description.ServerSelector) (driver.Server, error) {
	return m, nil
}
func (*recallMongoMock) Kind() description.TopologyKind { return description.Single }
func (m *recallMongoMock) Connection(context.Context) (driver.Connection, error) {
	return m, nil
}
func (*recallMongoMock) RTTMonitor() driver.RTTMonitor { return nil }
func (m *recallMongoMock) ReadWireMessage(context.Context) ([]byte, error) {
	select {
	case reply := <-m.ReadResp:
		return reply, nil
	default:
		return nil, errors.New("no mock response queued")
	}
}

func (m *recallMongoMock) addResponses(responses ...bson.D) {
	m.Helper()
	for _, response := range responses {
		doc, err := bson.Marshal(response)
		if err != nil {
			m.Fatal(err)
		}
		idx, reply := wiremessage.AppendHeaderStart(nil, wiremessage.NextRequestID(), 0, wiremessage.OpMsg)
		reply = wiremessage.AppendMsgFlags(reply, 0)
		reply = wiremessage.AppendMsgSectionType(reply, wiremessage.SingleDocument)
		reply = append(reply, doc...)
		m.ReadResp <- bsoncore.UpdateLength(reply, idx, int32(len(reply)))
	}
}

func (m *recallMongoMock) cursorResponse(batch ...bson.D) bson.D {
	arr := make(bson.A, len(batch))
	for i, doc := range batch {
		arr[i] = doc
	}
	return bson.D{{Key: "ok", Value: 1}, {Key: "cursor", Value: bson.M{
		"id": int64(0), "ns": m.Coll.Database().Name() + "." + m.Coll.Name(), "firstBatch": arr,
	}}}
}

func (m *recallMongoMock) nextEvent() *event.CommandStartedEvent {
	m.Helper()
	if len(m.events) == 0 {
		m.Fatal("missing Mongo command")
	}
	e := m.events[0]
	m.events = m.events[1:]
	return e
}

func TestRecallConfirmsPartialMongoWrites(t *testing.T) {
	t.Run("unordered error", func(t *testing.T) {
		mt := newRecallMongoMock(t)
		scope := models.RecallScope{AppKey: "app", ConverId: "group", SubChannel: "sub", SenderId: "author", Begin: 1, End: 9}
		rows := []models.RecallRow{{MsgId: "ok", SendTime: 2}, {MsgId: "failed", SendTime: 1}}
		mt.addResponses(bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}, {Key: "writeErrors", Value: bson.A{bson.M{"index": 1, "code": 121, "errmsg": "failed validation"}}}},
			mt.cursorResponse(bson.D{{Key: "msg_id", Value: "ok"}}))
		ids, err := (&recallHistoryStore{mt.Coll}).Replace(context.Background(), scope, rows)
		if err == nil || !slices.Equal(ids, []string{"ok"}) {
			mt.Fatalf("ids=%v err=%v", ids, err)
		}
		write, read := mt.nextEvent(), mt.nextEvent()
		if write.CommandName != "update" || write.Command.Lookup("ordered").Boolean() || read.CommandName != "find" {
			mt.Fatalf("write=%v read=%v", write, read)
		}
		f := read.Command.Lookup("filter").Document()
		for k, v := range map[string]string{"app_key": "app", "conver_id": "group", "sub_channel": "sub", "sender_id": "author", "msg_type": "jg:recallinfo"} {
			if f.Lookup(k).StringValue() != v {
				mt.Fatalf("unexpected confirmation filter %s", f)
			}
		}
		pairs, err := f.Lookup("$or").Array().Values()
		if err != nil || len(pairs) != len(rows) {
			mt.Fatalf("unexpected message filter %s", f)
		}
		for i, pair := range pairs {
			if pair.Document().Lookup("msg_id").StringValue() != rows[i].MsgId || pair.Document().Lookup("send_time").Int64() != rows[i].SendTime {
				mt.Fatalf("wrong identity: %s", pair)
			}
		}
	})
}

func TestMongoRecallByIDs(t *testing.T) {
	t.Run("page and replace", func(t *testing.T) {
		mt := newRecallMongoMock(t)
		scope := models.RecallScope{AppKey: "app", ConverId: "group", SubChannel: "sub", SenderId: "ignored", Begin: 20, End: 10, MsgIds: []string{"a", "b"}}
		mt.addResponses(mt.cursorResponse(bson.D{{Key: "msg_id", Value: "a"}, {Key: "send_time", Value: int64(5)}, {Key: "sender_id", Value: "alice"}, {Key: "msg_body", Value: []byte("original")}}),
			bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}, {Key: "nModified", Value: 1}})
		store := recallHistoryStore{mt.Coll}
		page, err := store.Page(context.Background(), scope, nil, 100)
		if err != nil || len(page) != 1 || page[0].SenderId != "alice" || string(page[0].MsgBody) != "original" {
			mt.Fatalf("page %v, err=%v", page, err)
		}
		page[0].Replacement = []byte("marker")
		ids, err := store.Replace(context.Background(), scope, append(page, models.RecallRow{MsgId: "outside", SendTime: 6}))
		if err != nil || !slices.Equal(ids, []string{"a"}) {
			mt.Fatalf("confirmed %v, err=%v", ids, err)
		}
		read := mt.nextEvent().Command.Lookup("filter").Document()
		selection, err := read.Lookup("msg_id").Document().Lookup("$in").Array().Values()
		if err != nil || len(selection) != 2 || selection[0].StringValue() != "a" || selection[1].StringValue() != "b" || read.Lookup("send_time").Type != 0 {
			mt.Fatalf("ID page filter %s", read)
		}
		updates, err := mt.nextEvent().Command.Lookup("updates").Array().Values()
		if err != nil || len(updates) != 1 {
			mt.Fatal("expected exactly one update")
		}
		update := updates[0].Document()
		write := update.Lookup("q").Document()
		if write.Lookup("msg_id").StringValue() != "a" || write.Lookup("send_time").Int64() != 5 {
			mt.Fatalf("wrong identity %s", write)
		}
		set := update.Lookup("u").Document().Lookup("$set").Document()
		fields, err := set.Elements()
		_, body := set.Lookup("msg_body").Binary()
		if err != nil || len(fields) != 2 || string(body) != "marker" || set.Lookup("msg_type").StringValue() != "jg:recallinfo" {
			mt.Fatalf("unexpected update fields %s", set)
		}
		for _, f := range []bson.Raw{read, write} {
			if f.Lookup("app_key").StringValue() != "app" || f.Lookup("conver_id").StringValue() != "group" || f.Lookup("sub_channel").StringValue() != "sub" || f.Lookup("sender_id").Type != 0 ||
				f.Lookup("is_delete").Document().Lookup("$ne").Int32() != 1 || f.Lookup("msg_type").Document().Lookup("$ne").StringValue() != "jg:recallinfo" {
				mt.Fatalf("incorrect scope %s", f)
			}
		}
	})
}

func TestMongoRecallRangeCursorAndLimit(t *testing.T) {
	t.Run("range page", func(t *testing.T) {
		mt := newRecallMongoMock(t)
		ctx := context.Background()
		store := recallHistoryStore{mt.Coll}
		scope := models.RecallScope{AppKey: "app", ConverId: "private", SenderId: "author", Begin: 1, End: 9}
		if rows, err := store.Page(ctx, scope, nil, 0); err != nil || len(rows) != 0 || len(mt.events) != 0 {
			mt.Fatalf("no scan expected for zero limit, rows=%v err=%v", rows, err)
		}
		mt.addResponses(mt.cursorResponse())
		if _, err := store.Page(ctx, scope, &models.RecallRow{SendTime: 5, MsgId: "cursor"}, models.BatchRecallRequestLimit+1); err != nil {
			mt.Fatal(err)
		}
		command := mt.nextEvent().Command
		order, err := command.Lookup("sort").Document().Elements()
		if err != nil || len(order) != 2 || order[0].Key() != "send_time" || order[1].Key() != "msg_id" || order[0].Value().Int32() != -1 || order[1].Value().Int32() != -1 ||
			command.Lookup("limit").AsInt64() != int64(models.BatchRecallRequestLimit) || command.Lookup("collation").Document().Lookup("locale").StringValue() != "simple" {
			mt.Fatalf("wrong sort, limit or collation: %s", command)
		}
		f := command.Lookup("filter").Document()
		times := f.Lookup("send_time").Document()
		cursor, err := f.Lookup("$or").Array().Values()
		if err != nil || len(cursor) != 2 || times.Lookup("$gte").Int64() != 1 || times.Lookup("$lte").Int64() != 9 || f.Lookup("sender_id").StringValue() != "author" ||
			cursor[0].Document().Lookup("send_time").Document().Lookup("$lt").Int64() != 5 || cursor[1].Document().Lookup("send_time").Int64() != 5 ||
			cursor[1].Document().Lookup("msg_id").Document().Lookup("$lt").StringValue() != "cursor" {
			mt.Fatalf("incorrect range/cursor %s", f)
		}
	})
}
