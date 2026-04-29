package memberproducer

type MemberRankChanged struct {
	UserId     string `json:"user_id"`
	OldRank    string `json:"old_rank"`
	NewRank    string `json:"new_rank"`
	TotalPoint int64  `json:"total_point"`
}
