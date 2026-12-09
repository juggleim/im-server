package actors

import (
	"context"
	"im-server/commons/bases"
	"im-server/commons/errs"
	"im-server/commons/gmicro/actorsystem"
	"im-server/commons/pbdefines/pbobjs"
	"im-server/services/commonservices/logs"
	"im-server/services/historymsg/services"

	"google.golang.org/protobuf/proto"
)

type BatchRecallMsgActor struct{ bases.BaseActor }

func (actor *BatchRecallMsgActor) OnReceive(ctx context.Context, input proto.Message) {
	req, ok := input.(*pbobjs.BatchRecallMsgReq)
	if !ok {
		logs.WithContext(ctx).WithField("method", "batch_recall_msg").Errorf("input is illegal. input:%v", input)
		actor.Sender.Tell(bases.CreateQueryAckWraper(ctx, errs.IMErrorCode_PBILLEGAL, nil), actorsystem.NoSender)
		return
	}
	code := services.BatchRecallMsg(ctx, req)
	actor.Sender.Tell(bases.CreateQueryAckWraper(ctx, code, nil), actorsystem.NoSender)
}

func (actor *BatchRecallMsgActor) CreateInputObj() proto.Message {
	return &pbobjs.BatchRecallMsgReq{}
}
