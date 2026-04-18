package model

import "time"

type Member struct {
	UserID        string
	Rank          string
	TotalPoint    int64
	LifetimePoint int64
	TierUpdatedAt time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NewMember(
	userID string,
	point int64,
	rank string,
) *Member {

	now := time.Now()

	return &Member{
		UserID:        userID,
		Rank:          rank,
		TotalPoint:    point,
		LifetimePoint: point,
		TierUpdatedAt: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func (m *Member) UpdatePoint(
	point int64,
) {

	m.TotalPoint += point
	m.LifetimePoint += point
	m.UpdatedAt = time.Now()
}

func (m *Member) UpdateRank(
	rank string,
) {

	m.Rank = rank
	m.TierUpdatedAt = time.Now()
	m.UpdatedAt = time.Now()
}
