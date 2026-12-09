package mongodbs

import (
	"context"
	"errors"
	"slices"

	"im-server/commons/pbdefines/pbobjs"
	"im-server/services/commonservices/msgdefines"
	"im-server/services/historymsg/storages/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type recallHistoryStore struct{ collection *mongo.Collection }

var _ models.RecallHistoryStorage = (*recallHistoryStore)(nil)

// NewRecallHistoryStore selects the existing group or private history collection.
func NewRecallHistoryStore(channel pbobjs.ChannelType) *recallHistoryStore {
	if channel == pbobjs.ChannelType_Group {
		return &recallHistoryStore{(&GroupHisMsgDao{}).getCollection()}
	}
	return &recallHistoryStore{(&PrivateHisMsgDao{}).getCollection()}
}

func recallFilter(scope models.RecallScope) bson.M {
	filter := bson.M{
		"app_key": scope.AppKey, "conver_id": scope.ConverId, "sub_channel": scope.SubChannel,
		"msg_type": bson.M{"$ne": msgdefines.CmdMsgType_RecallInfo}, "is_delete": bson.M{"$ne": 1},
	}
	if len(scope.MsgIds) == 0 {
		filter["sender_id"] = scope.SenderId
	}
	return filter
}

func (s *recallHistoryStore) Page(ctx context.Context, scope models.RecallScope, before *models.RecallRow, limit int) ([]models.RecallRow, error) {
	if limit <= 0 {
		return nil, nil
	}
	if s.collection == nil {
		return nil, errors.New("no mongo client")
	}
	filter := recallFilter(scope)
	if len(scope.MsgIds) > 0 {
		filter["msg_id"] = bson.M{"$in": scope.MsgIds}
	} else {
		filter["send_time"] = bson.M{"$gte": scope.Begin, "$lte": scope.End}
	}
	if before != nil {
		filter["$or"] = bson.A{bson.M{"send_time": bson.M{"$lt": before.SendTime}}, bson.M{"send_time": before.SendTime, "msg_id": bson.M{"$lt": before.MsgId}}}
	}
	opts := options.Find().SetSort(bson.D{{Key: "send_time", Value: -1}, {Key: "msg_id", Value: -1}}).
		SetLimit(int64(min(limit, models.BatchRecallRequestLimit))).SetCollation(&options.Collation{Locale: "simple"}).
		SetProjection(bson.M{"sender_id": 1, "send_time": 1, "msg_id": 1, "msg_seq_no": 1, "msg_body": 1})
	cur, err := s.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	var rows []models.RecallRow
	err = cur.All(ctx, &rows)
	return rows, err
}

func (s *recallHistoryStore) Replace(ctx context.Context, scope models.RecallScope, rows []models.RecallRow) ([]string, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	if s.collection == nil {
		return nil, errors.New("no mongo client")
	}
	writes := make([]mongo.WriteModel, 0, len(rows))
	selected := make([]models.RecallRow, 0, len(rows))
	for _, row := range rows {
		if len(scope.MsgIds) > 0 {
			if !slices.Contains(scope.MsgIds, row.MsgId) {
				continue
			}
		} else if row.SendTime < scope.Begin || row.SendTime > scope.End {
			continue
		}
		selected = append(selected, row)
		filter := recallFilter(scope)
		filter["msg_id"], filter["send_time"] = row.MsgId, row.SendTime
		// Like the existing single recall, update only the type and body.
		writes = append(writes, mongo.NewUpdateOneModel().SetFilter(filter).SetCollation(&options.Collation{Locale: "simple"}).SetUpdate(bson.M{"$set": bson.M{
			"msg_type": msgdefines.CmdMsgType_RecallInfo, "msg_body": row.Replacement,
		}}))
	}
	if len(writes) == 0 {
		return nil, nil
	}
	result, writeErr := s.collection.BulkWrite(ctx, writes, options.BulkWrite().SetOrdered(false))
	if writeErr == nil && result.MatchedCount == int64(len(selected)) {
		ids := make([]string, len(selected))
		for i, row := range selected {
			ids[i] = row.MsgId
		}
		return ids, nil
	}
	// An unordered write can both commit changes and return an error. Identify
	// the actual markers; the driver's aggregate count cannot identify the rows.
	pairs := make(bson.A, 0, len(selected))
	for _, row := range selected {
		pairs = append(pairs, bson.M{"msg_id": row.MsgId, "send_time": row.SendTime})
	}
	filter := recallFilter(scope)
	filter["msg_type"] = msgdefines.CmdMsgType_RecallInfo
	filter["$or"] = pairs
	cur, err := s.collection.Find(ctx, filter, options.Find().SetCollation(&options.Collation{Locale: "simple"}).SetProjection(bson.M{"_id": 0, "msg_id": 1}))
	if err != nil {
		return nil, errors.Join(writeErr, err)
	}
	defer cur.Close(ctx)
	var ids []string
	for cur.Next(ctx) {
		var confirmed struct {
			MsgID string `bson:"msg_id"`
		}
		if err := cur.Decode(&confirmed); err != nil {
			return ids, errors.Join(writeErr, err)
		}
		ids = append(ids, confirmed.MsgID)
	}
	return ids, errors.Join(writeErr, cur.Err())
}
