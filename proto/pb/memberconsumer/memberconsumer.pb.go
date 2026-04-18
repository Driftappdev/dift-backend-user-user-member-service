package memberconsumer

type RewardPointEarned struct {
	EventId string `json:"event_id"`
	UserId  string `json:"user_id"`
	Point   int64  `json:"point"`
}
