package service

import (
	"context"
	"errors"
	"time"

	port "dift_user_insentive/user-member-service/internal/interface"
	"dift_user_insentive/user-member-service/internal/model"
)

type MemberService struct {
	repo     port.MemberRepository
	producer port.MemberProducer
	engine   *Engine
}

func New(
	repo port.MemberRepository,
	producer port.MemberProducer,
) *MemberService {

	return &MemberService{
		repo:     repo,
		producer: producer,
		engine:   NewEngine(),
	}
}

func (s *MemberService) GetMember(
	ctx context.Context,
	userID string,
) (*model.Member, error) {

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return s.repo.GetByUserID(ctx, userID)
}

func (s *MemberService) GetLeaderboard(
	ctx context.Context,
	limit int,
) ([]*model.Member, error) {

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return s.repo.GetLeaderboard(
		ctx,
		limit,
	)
}

func (s *MemberService) HandleRewardPoint(
	ctx context.Context,
	userID string,
	point int64,
) error {

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	member, err := s.repo.GetByUserID(
		ctx,
		userID,
	)

	if err != nil {

		if errors.Is(err, model.ErrMemberNotFound) {

			rank := s.engine.Calculate(point)

			member = model.NewMember(
				userID,
				point,
				rank,
			)

			return s.repo.Create(
				ctx,
				member,
			)
		}

		return err
	}

	oldRank := member.Rank

	member.UpdatePoint(point)

	newRank := s.engine.Calculate(
		member.TotalPoint,
	)

	if newRank != member.Rank {

		member.UpdateRank(newRank)
	}

	err = s.repo.Update(
		ctx,
		member,
	)

	if err != nil {
		return err
	}

	if oldRank != member.Rank {

		err = s.producer.PublishRankChanged(
			ctx,
			member,
			oldRank,
		)

		if err != nil {
			return err
		}
	}

	return nil
}
