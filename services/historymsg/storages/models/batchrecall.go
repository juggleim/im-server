package models

import (
	"context"

	"im-server/commons/pbdefines/pbobjs"
)

const BatchRecallRequestLimit = 1000

type RecallScope struct {
	AppKey, ConverId, SubChannel, SenderId string
	ChannelType                            pbobjs.ChannelType
	Begin, End                             int64
	MsgIds                                 []string
}

// Page by descending SendTime and bytewise MsgId so replicas agree on ordering.
// MySQL uses its local row ID as a final tie-breaker for duplicate rows.
type RecallRow struct {
	ID          int64  `bson:"-"`
	SendTime    int64  `bson:"send_time"`
	MsgId       string `bson:"msg_id"`
	SenderId    string `bson:"sender_id"`
	MsgSeqNo    int64  `bson:"msg_seq_no"`
	MsgBody     []byte `bson:"msg_body"`
	Replacement []byte `gorm:"-" bson:"-"`
}

type RecallHistoryStorage interface {
	Page(context.Context, RecallScope, *RecallRow, int) ([]RecallRow, error)
	// Replace returns the IDs confirmed recalled, including on partial failure.
	Replace(context.Context, RecallScope, []RecallRow) ([]string, error)
}
