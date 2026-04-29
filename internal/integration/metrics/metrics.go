package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	RewardEventsTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "reward_events_total",
			Help: "total reward events processed",
		},
	)

	RewardEventsFailed = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "reward_events_failed_total",
			Help: "total reward events failed",
		},
	)

	RankChangedTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "member_rank_changed_total",
			Help: "number of rank changes",
		},
	)
)

func Init() {

	prometheus.MustRegister(
		RewardEventsTotal,
		RewardEventsFailed,
		RankChangedTotal,
	)
}
