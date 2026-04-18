package nats

import (
	"time"

	"github.com/nats-io/nats.go"
)

func ConsumerOptions(
	durable string,
) []nats.SubOpt {

	return []nats.SubOpt{

		nats.Durable(durable),

		nats.ManualAck(),

		nats.AckWait(
			30 * time.Second,
		),

		nats.MaxDeliver(
			5,
		),

		nats.DeliverAll(),
	}
}
