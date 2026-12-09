package dbs

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"im-server/commons/dbcommons"
	"im-server/commons/pbdefines/pbobjs"
	"im-server/services/commonservices/msgdefines"
	"im-server/services/historymsg/storages/models"

	"gorm.io/gorm"
)

type recallHistoryStore struct {
	db    *gorm.DB
	table string
}

// RecallHistoryStores returns the single local MySQL history store for private
// or group messages. Other channels do not support batch recall.
func RecallHistoryStores(channel pbobjs.ChannelType) []models.RecallHistoryStorage {
	var table string
	switch channel {
	case pbobjs.ChannelType_Private:
		table = (PrivateHisMsgDao{}).TableName()
	case pbobjs.ChannelType_Group:
		table = (GroupHisMsgDao{}).TableName()
	default:
		return nil
	}
	return []models.RecallHistoryStorage{recallHistoryStore{db: dbcommons.GetDb(), table: table}}
}

func recallScopeCondition(scope models.RecallScope) (string, []interface{}) {
	// Collation-aware lookups use the indexes. Binary predicates additionally
	// enforce byte-exact scope on the case/accent-insensitive history tables.
	cond := "app_key=? AND conver_id=? AND sub_channel=? AND app_key=CAST(? AS BINARY) AND conver_id=CAST(? AS BINARY) AND sub_channel=CAST(? AS BINARY) AND is_delete=0"
	args := []interface{}{scope.AppKey, scope.ConverId, scope.SubChannel, scope.AppKey, scope.ConverId, scope.SubChannel}
	if len(scope.MsgIds) > 0 {
		return cond + " AND msg_id IN ? AND CAST(msg_id AS BINARY) IN ?", append(args, scope.MsgIds, scope.MsgIds)
	}
	return cond + " AND sender_id=? AND sender_id=CAST(? AS BINARY) AND send_time BETWEEN ? AND ?",
		append(args, scope.SenderId, scope.SenderId, scope.Begin, scope.End)
}

func (s recallHistoryStore) scoped(ctx context.Context, scope models.RecallScope) *gorm.DB {
	cond, args := recallScopeCondition(scope)
	return s.db.WithContext(ctx).Table(s.table).Where(cond, args...)
}

func (s recallHistoryStore) Page(ctx context.Context, scope models.RecallScope, before *models.RecallRow, limit int) ([]models.RecallRow, error) {
	if limit <= 0 {
		return nil, nil
	}
	// The caller tracks the request-wide remaining budget across pages.
	limit = min(limit, models.BatchRecallRequestLimit)
	q := s.scoped(ctx, scope).Where("msg_type<>?", msgdefines.CmdMsgType_RecallInfo)
	if before != nil {
		q = q.Where("(send_time < ? OR (send_time = ? AND (CAST(msg_id AS BINARY) < ? OR (CAST(msg_id AS BINARY) = ? AND id < ?))))",
			before.SendTime, before.SendTime, before.MsgId, before.MsgId, before.ID)
	}
	const columns = "id,send_time,msg_id,msg_seq_no,msg_body,sender_id"
	const tieOrder = "CAST(msg_id AS BINARY) DESC,id DESC"
	var rows []models.RecallRow
	if len(scope.MsgIds) > 0 {
		err := q.Select(columns).Order("send_time DESC," + tieOrder).Limit(limit).Scan(&rows).Error
		return rows, err
	}
	// Both local tables index (app_key,conver_id,sub_channel,sender_id,send_time).
	// Stream the range in index order; only a tie at the page boundary needs
	// a second query, rather than sorting the whole matching time range.
	q = q.Select("/*+ INDEX(" + s.table + " idx_sender_time) */ " + columns).Session(&gorm.Session{})
	if err := q.Order("send_time DESC").Limit(limit + 1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) > limit {
		boundary := rows[limit].SendTime
		rows = rows[:limit]
		first := len(rows)
		for first > 0 && rows[first-1].SendTime == boundary {
			first--
		}
		if first < len(rows) {
			var ties []models.RecallRow
			if err := q.Where("send_time=?", boundary).Order(tieOrder).Limit(limit - first).Scan(&ties).Error; err != nil {
				return nil, err
			}
			rows = append(rows[:first], ties...)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.SendTime != b.SendTime {
			return a.SendTime > b.SendTime
		}
		if a.MsgId != b.MsgId {
			return a.MsgId > b.MsgId
		}
		return a.ID > b.ID
	})
	return rows, nil
}

func (s recallHistoryStore) Replace(ctx context.Context, scope models.RecallScope, rows []models.RecallRow) ([]string, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	if len(rows) > models.BatchRecallRequestLimit {
		return nil, fmt.Errorf("batch recall: %d rows exceed the limit of %d", len(rows), models.BatchRecallRequestLimit)
	}
	var expr strings.Builder
	expr.WriteString("CASE id")
	args := make([]interface{}, 0, len(rows)*2)
	ids := make([]int64, 0, len(rows))
	firstTime, lastTime := rows[0].SendTime, rows[0].SendTime
	for _, row := range rows {
		expr.WriteString(" WHEN ? THEN ?")
		args = append(args, row.ID, row.Replacement)
		ids = append(ids, row.ID)
		firstTime, lastTime = min(firstTime, row.SendTime), max(lastTime, row.SendTime)
	}
	expr.WriteString(" ELSE msg_body END")
	cond, filters := recallScopeCondition(scope)
	// MySQL evaluates these assignments left to right: back up the stored
	// body before replacing it. Without the backup column the UPDATE fails.
	query := "UPDATE `" + s.table + "` SET original_msg_body=IFNULL(original_msg_body,msg_body), msg_body=" + expr.String() +
		", msg_type=? WHERE " + cond + " AND msg_type<>? AND id IN ? AND send_time BETWEEN ? AND ?"
	args = append(args, msgdefines.CmdMsgType_RecallInfo)
	args = append(args, filters...)
	args = append(args, msgdefines.CmdMsgType_RecallInfo, ids, firstTime, lastTime)
	updated := s.db.WithContext(ctx).Exec(query, args...)
	if updated.Error != nil {
		return nil, updated.Error
	}
	confirmed := make([]string, 0, len(rows))
	if updated.RowsAffected == int64(len(rows)) {
		for _, row := range rows {
			confirmed = append(confirmed, row.MsgId)
		}
		return confirmed, nil
	}
	// Recheck the scope: some rows may have been recalled or deleted since Page.
	err := s.scoped(ctx, scope).Where("id IN ? AND send_time BETWEEN ? AND ? AND msg_type=?", ids, firstTime, lastTime, msgdefines.CmdMsgType_RecallInfo).Pluck("msg_id", &confirmed).Error
	return confirmed, err
}
