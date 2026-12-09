package services

import (
	"context"
	"encoding/json"

	"im-server/commons/bases"
	"im-server/commons/errs"
	"im-server/commons/gmicro/utils"
	"im-server/commons/pbdefines/pbobjs"
	"im-server/commons/tools"
	"im-server/services/commonservices"
	"im-server/services/commonservices/logs"
	"im-server/services/commonservices/msgdefines"
	converStorages "im-server/services/conversation/storages"
	"im-server/services/historymsg/storages"
	"im-server/services/historymsg/storages/models"

	"github.com/gammazero/workerpool"
)

const batchRecallPageSize = 100

// Limit concurrent range scans and bulk writes per history node.
var batchRecallWorkers = workerpool.New(4)

type batchRecallCommand struct {
	SenderId    string             `json:"sender_id"`
	Begin       int64              `json:"begin"`
	End         int64              `json:"end"`
	ChannelType pbobjs.ChannelType `json:"channel_type"`
}

func BatchRecallMsg(ctx context.Context, req *pbobjs.BatchRecallMsgReq) errs.IMErrorCode {
	return batchRecallMsg(ctx, req, sendRecallCommand, func(scope models.RecallScope) {
		background := context.WithoutCancel(ctx)
		batchRecallWorkers.Submit(func() {
			defer utils.Recovery()
			replaceRecallHistory(background, scope, storages.RecallHistoryStores(scope.ChannelType)...)
		})
	})
}

func sendRecallCommand(ctx context.Context, from, target string, channel pbobjs.ChannelType, msg *pbobjs.UpMsg) errs.IMErrorCode {
	send := commonservices.SyncPrivateMsg
	if channel == pbobjs.ChannelType_Group {
		send = commonservices.SyncGroupMsg
	}
	code, _, _, _ := send(ctx, from, target, msg)
	return code
}

func batchRecallMsg(ctx context.Context, req *pbobjs.BatchRecallMsgReq,
	send func(context.Context, string, string, pbobjs.ChannelType, *pbobjs.UpMsg) errs.IMErrorCode, start func(models.RecallScope)) errs.IMErrorCode {
	if !bases.GetIsFromApiFromCtx(ctx) {
		return errs.IMErrorCode_MSG_NO_Permission
	}
	from, appKey := bases.GetRequesterIdFromCtx(ctx), bases.GetAppKeyFromCtx(ctx)
	if req == nil || from == "" || appKey == "" || req.TargetId == "" ||
		(len(req.MsgIds) == 0 && (req.SenderId == "" || req.BeginTime < 0 || req.EndTime < req.BeginTime)) ||
		(req.ChannelType != pbobjs.ChannelType_Private && req.ChannelType != pbobjs.ChannelType_Group) {
		return errs.IMErrorCode_MSG_PARAM_ILLEGAL
	}
	scope := models.RecallScope{
		AppKey: appKey, ConverId: commonservices.GetConversationId(from, req.TargetId, req.ChannelType),
		ChannelType: req.ChannelType, SubChannel: req.SubChannel,
	}
	var command any
	if len(req.MsgIds) > 0 {
		if !msgdefines.ValidBatchRecallIDs(req.MsgIds) {
			return errs.IMErrorCode_MSG_PARAM_ILLEGAL
		}
		scope.MsgIds = tools.DistinctStringArray(req.MsgIds)
		command = struct {
			MsgIds      []string           `json:"msg_ids"`
			ChannelType pbobjs.ChannelType `json:"channel_type"`
		}{MsgIds: scope.MsgIds, ChannelType: scope.ChannelType}
	} else {
		scope.SenderId = req.SenderId
		scope.Begin, scope.End = req.BeginTime, req.EndTime
		command = batchRecallCommand{SenderId: scope.SenderId, Begin: scope.Begin, End: scope.End, ChannelType: scope.ChannelType}
	}
	content, err := json.Marshal(command)
	if err != nil {
		return errs.IMErrorCode_MSG_DEFAULT
	}
	code := send(ctx, from, req.TargetId, req.ChannelType, &pbobjs.UpMsg{
		MsgType: msgdefines.CmdMsgType_RecallCustom, Flags: msgdefines.SetCmdMsg(0), MsgContent: content, SubChannel: req.SubChannel,
	})
	if code != errs.IMErrorCode_SUCCESS {
		return code
	}
	start(scope)
	return errs.IMErrorCode_SUCCESS
}

// MySQL dual writes can leave different candidates in the two tables. Merge
// their descending streams so both copies of a message share one request slot.
type recallHistorySource struct {
	store  models.RecallHistoryStorage
	cursor *models.RecallRow
	page   []models.RecallRow
	done   bool
	batch  []models.RecallRow
}

func (s *recallHistorySource) head(ctx context.Context, scope models.RecallScope, limit int) (*models.RecallRow, error) {
	if len(s.page) == 0 && !s.done {
		rows, err := s.store.Page(ctx, scope, s.cursor, limit)
		s.done = err != nil || len(rows) < limit
		if err != nil {
			return nil, err
		}
		s.page = rows
		if len(rows) > 0 {
			last := rows[len(rows)-1]
			s.cursor = &models.RecallRow{SendTime: last.SendTime, MsgId: last.MsgId, ID: last.ID}
		}
	}
	if len(s.page) == 0 {
		return nil, nil
	}
	return &s.page[0], nil
}

func replaceRecallHistory(ctx context.Context, scope models.RecallScope, stores ...models.RecallHistoryStorage) {
	log := logs.WithContext(ctx).WithField("app_key", scope.AppKey).WithField("conver_id", scope.ConverId).WithField("sender_id", scope.SenderId)
	sources := make([]recallHistorySource, len(stores))
	for i, store := range stores {
		sources[i].store = store
	}
	for remaining := models.BatchRecallRequestLimit; remaining > 0; {
		limit := min(batchRecallPageSize, remaining)
		selected := 0
		for selected < limit {
			var newest *models.RecallRow
			for i := range sources {
				row, err := sources[i].head(ctx, scope, min(batchRecallPageSize, remaining-selected))
				if err != nil {
					log.Errorf("failed to query batch recall history: %v", err)
				}
				if row != nil && (newest == nil || row.SendTime > newest.SendTime || (row.SendTime == newest.SendTime && row.MsgId > newest.MsgId)) {
					newest = row
				}
			}
			if newest == nil {
				break
			}
			for i := range sources {
				s := &sources[i]
				if len(s.page) == 0 {
					continue
				}
				row := s.page[0]
				if row.SendTime != newest.SendTime || row.MsgId != newest.MsgId {
					continue
				}
				s.page = s.page[1:]
				s.batch = append(s.batch, row)
			}
			// An attempted message consumes a slot even if decoding or writing fails.
			selected++
		}
		for i := range sources {
			s := &sources[i]
			writeRecallBatch(ctx, scope, s.store, s.batch, log, clearRecalledMentions)
			s.batch = nil
		}
		remaining -= selected
		if selected < limit {
			return
		}
	}
}

func clearRecalledMentions(appKey string, ids []string) error {
	return converStorages.NewMentionMsgStorage().DelOnlyByMsgIds(appKey, ids)
}

func writeRecallBatch(ctx context.Context, scope models.RecallScope, store models.RecallHistoryStorage, rows []models.RecallRow, log *logs.LogEntity, clearMentions func(string, []string) error) {
	batch := rows[:0]
	for _, row := range rows {
		body, err := recallHistoryBody(scope, row)
		if err != nil {
			log.Errorf("failed to prepare recall for %s: %v", row.MsgId, err)
			continue
		}
		row.Replacement = body
		batch = append(batch, row)
	}
	if len(batch) == 0 {
		return
	}
	ids, err := store.Replace(ctx, scope, batch)
	if err != nil {
		log.Errorf("failed to replace batch ending at %s: %v", batch[len(batch)-1].MsgId, err)
	}
	if scope.ChannelType == pbobjs.ChannelType_Group && len(ids) > 0 {
		if err := clearMentions(scope.AppKey, ids); err != nil {
			log.Errorf("failed to clear recalled mentions: %v", err)
		}
	}
}

func recallHistoryBody(scope models.RecallScope, row models.RecallRow) ([]byte, error) {
	var original pbobjs.DownMsg
	if err := tools.PbUnMarshal(row.MsgBody, &original); err != nil {
		return nil, err
	}
	content, err := json.Marshal(RecallMsgContent{MsgId: row.MsgId, MsgTime: row.SendTime, Exts: map[string]string{}})
	if err != nil {
		return nil, err
	}
	sender := scope.SenderId
	if len(scope.MsgIds) > 0 {
		sender = row.SenderId
	}
	return tools.PbMarshal(&pbobjs.DownMsg{
		SenderId: sender, TargetId: original.TargetId, ChannelType: scope.ChannelType, SubChannel: scope.SubChannel,
		MsgId: row.MsgId, MsgTime: row.SendTime, MsgSeqNo: row.MsgSeqNo, MsgType: msgdefines.CmdMsgType_RecallInfo,
		MsgContent: content, Flags: msgdefines.SetCountMsg(msgdefines.SetStoreMsg(0)),
		ToUserIds: original.ToUserIds, DestroyTime: original.DestroyTime, LifeTimeAfterRead: original.LifeTimeAfterRead,
	})
}
