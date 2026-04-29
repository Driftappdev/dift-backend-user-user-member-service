package DLQ

import (
	"github.com/nats-io/nats.go"
)

type DLQProducer struct {
	js nats.JetStreamContext
}

func NewDLQProducer(
	js nats.JetStreamContext,
) *DLQProducer {

	return &DLQProducer{
		js: js,
	}
}

func (p *DLQProducer) Publish(
	subject string,
	data []byte,
) error {

	dlqSubject := subject + ".dlq"

	_, err := p.js.Publish(
		dlqSubject,
		data,
	)

	return err
}
