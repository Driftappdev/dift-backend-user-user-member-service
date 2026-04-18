package service

import (
	"sort"
)

type Tier struct {
	Rank     string
	MinPoint int64
}

type Engine struct {
	tiers []Tier
}

func NewEngine() *Engine {

	tiers := []Tier{

		{
			Rank:     "bronze",
			MinPoint: 0,
		},

		{
			Rank:     "silver",
			MinPoint: 1000,
		},

		{
			Rank:     "gold",
			MinPoint: 5000,
		},

		{
			Rank:     "platinum",
			MinPoint: 10000,
		},
	}

	sort.Slice(
		tiers,
		func(i, j int) bool {
			return tiers[i].MinPoint < tiers[j].MinPoint
		},
	)

	return &Engine{
		tiers: tiers,
	}
}

func (e *Engine) Calculate(
	point int64,
) string {

	current := "bronze"

	for _, tier := range e.tiers {

		if point >= tier.MinPoint {

			current = tier.Rank
		}
	}

	return current
}
