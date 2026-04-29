package nats

import (
	"context"
	"encoding/json"

	"github.com/nats-io/nats.go"

	"dift_user_insentive/user-member-service/internal/dto/event"
	"dift_user_insentive/user-member-service/internal/model"

	producer "dift_user_insentive/user-member-service/internal/interface"
)

type MemberProducer struct {
	js nats.JetStreamContext
}

func NewMemberProducer(
	js nats.JetStreamContext,
) producer.MemberProducer {

	return &MemberProducer{
		js: js,
	}
}

func (p *MemberProducer) PublishRankChanged(
	ctx context.Context,
	member *model.Member,
	oldRank string,
) error {

	evt := event.RankChangedToProto(
		member,
		oldRank,
	)

	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}

	_, err = p.js.Publish(
		"member.rank.changed",
		data,
	)

	return err
}
