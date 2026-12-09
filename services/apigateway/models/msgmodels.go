package models

import (
	"encoding/json"
	"errors"
)

type SendMsgReq struct {
	SenderId          string       `json:"sender_id"`
	ReceiverId        string       `json:"receiver_id"`
	TargetId          string       `json:"target_id"`
	TargetIds         []string     `json:"target_ids"`
	ToUserIds         []string     `json:"to_user_ids"`
	MsgType           string       `json:"msg_type"`
	MsgContent        string       `json:"msg_content"`
	IsStorage         *bool        `json:"is_storage"`
	IsCount           *bool        `json:"is_count"`
	IsNotifySender    *bool        `json:"is_notify_sender"`
	IsState           *bool        `json:"is_state"`
	IsCmd             *bool        `json:"is_cmd"`
	MentionInfo       *MentionInfo `json:"mention_info"`
	ReferMsg          *ReferMsg    `json:"refer_msg"`
	PushData          *PushData    `json:"push_data"`
	LifeTime          int64        `json:"life_time"`
	LifeTimeAfterRead int64        `json:"life_time_after_read"`

	MsgId *string `json:"msg_id,omitempty"`
}

type PushData struct {
	PushTitle string `json:"push_title"`
	PushText  string `json:"push_text"`
	PushExtra string `json:"push_extra"`
	PushLevel int    `json:"push_level"`
}

type MentionInfo struct {
	MentionType   string      `json:"mention_type"`
	TargetUsers   []*UserInfo `json:"target_users"`
	TargetUserIds []string    `json:"target_user_ids"`
}

type ReferMsg struct {
	MsgId       string `json:"msg_id"`
	SenderId    string `json:"sender_id"`
	TargetId    string `json:"target_id"`
	ChannelType int    `json:"channel_type"`
	MsgType     string `json:"msg_type"`
	MsgTime     int64  `json:"msg_time"`
	MsgContent  string `json:"msg_content"`
}

type SendGrpCastMsgReq struct {
	SenderId      string          `json:"sender_id"`
	TargetId      string          `json:"target_id"`
	MsgType       string          `json:"msg_type"`
	MsgContent    string          `json:"msg_content"`
	TargetConvers []*Conversation `json:"target_convers"`
}

type SendBrdCastMsgReq struct {
	SenderId   string `json:"sender_id"`
	MsgType    string `json:"msg_type"`
	MsgContent string `json:"msg_content"`
	IsStorage  *bool  `json:"is_storage"`
}

/*
MentionType mentionType = 1;

	repeated UserInfo targetUsers = 2;
*/
type SendMsgResp struct {
	MsgId   string `json:"msg_id"`
	MsgTime int64  `json:"msg_time"`
	MsgSeq  int64  `json:"msg_seq"`
}

type SendMsgRespItem struct {
	TargetId string `json:"target_id"`
	MsgId    string `json:"msg_id"`
}

type HisMsgs struct {
	Msgs       []*HisMsg `json:"msgs"`
	IsFinished bool      `json:"is_finished"`
}
type HisMsg struct {
	SenderId    string `json:"sender_id"`
	TargetId    string `json:"target_id"`
	ReceiverId  string `json:"receiver_id"`
	ChannelType int32  `json:"channel_type"`
	MsgId       string `json:"msg_id"`
	MsgTime     int64  `json:"msg_time"`
	MsgType     string `json:"msg_type"`
	MsgContent  string `json:"msg_content"`

	IsStorage *bool `json:"is_storage,omitempty"`
	IsCount   *bool `json:"is_count,omitempty"`
}

type CleanHisMsgsReq struct {
	FromId          string `json:"from_id"`
	TargetId        string `json:"target_id"`
	ChannelType     int32  `json:"channel_type"`
	CleanTime       int64  `json:"clean_time"`
	CleanTimeOffset int64  `json:"clean_time_offset"`
	CleanScope      int    `json:"clean_scope"`
	SenderId        string `json:"sender_id,omitempty"`
}

type RecallHisMsgsReq struct {
	FromId      string            `json:"from_id"`
	TargetId    string            `json:"target_id"`
	ChannelType int32             `json:"channel_type"`
	MsgId       string            `json:"msg_id"`
	MsgTime     int64             `json:"msg_time"`
	Exts        map[string]string `json:"exts"`

	CheckPermission bool `json:"check_permission"`
}

// RecallMsgIDs distinguishes an omitted selector from a malformed explicit one.
type RecallMsgIDs []string

func (ids *RecallMsgIDs) UnmarshalJSON(data []byte) error {
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	if list == nil {
		return errors.New("msg_ids must be an array")
	}
	*ids = list
	return nil
}

type BatchRecallHisMsgsReq struct {
	FromId      string       `json:"from_id"`
	TargetId    string       `json:"target_id"`
	SubChannel  string       `json:"sub_channel"`
	ChannelType int32        `json:"channel_type"`
	SenderId    string       `json:"sender_id"`
	BeginTime   int64        `json:"begin"`
	EndTime     int64        `json:"end"`
	MsgIds      RecallMsgIDs `json:"msg_ids,omitempty"`
}

type ModifyHisMsgReq struct {
	FromId      string `json:"from_id"`
	TargetId    string `json:"target_id"`
	ChannelType int32  `json:"channel_type"`
	MsgId       string `json:"msg_id"`
	MsgType     string `json:"msg_type"`
	MsgContent  string `json:"msg_content"`

	CheckPermission bool `json:"check_permission"`
}

type DelHisMsgsReq struct {
	SubChannel  string       `json:"sub_channel"`
	FromId      string       `json:"from_id"`
	TargetId    string       `json:"target_id"`
	ChannelType int32        `json:"channel_type"`
	DelScope    int          `json:"del_scope"`
	Msgs        []*SimpleMsg `json:"msgs"`

	CheckPermission bool `json:"check_permission"`
}
type SimpleMsg struct {
	MsgId        string `json:"msg_id"`
	MsgTime      int64  `json:"msg_time"`
	MsgReadIndex int64  `json:"msg_read_index"`
}

type StreamMsg struct {
	MsgId          string `json:"msg_id"`
	FromId         string `json:"from_id"`
	TargetId       string `json:"target_id"`
	PartialContent string `json:"partial_content"`
	Seq            int    `json:"seq"`
	IsFinished     bool   `json:"is_finished"`
}
