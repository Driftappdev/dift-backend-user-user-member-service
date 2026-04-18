package member

type Member struct {
	UserId        string `json:"user_id"`
	Rank          string `json:"rank"`
	TotalPoint    int64  `json:"total_point"`
	LifetimePoint int64  `json:"lifetime_point"`
}
