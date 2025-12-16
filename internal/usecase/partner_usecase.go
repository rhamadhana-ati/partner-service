package usecase

import (
	"context"
	"errors"
	"time"

	"partner-service/internal/domain/entity"
	"partner-service/internal/domain/repository"

	"github.com/google/uuid"
)

type partnerUsecase struct {
	repo repository.PartnerRepository
}

func NewPartnerUsecase(repo repository.PartnerRepository) PartnerUsecase {
	return &partnerUsecase{
		repo: repo,
	}
}

func (s *partnerUsecase) CreatePartner(ctx context.Context, name, email, phone string) (*entity.Partner, error) {
	partner := &entity.Partner{
		ID:        uuid.New().String(),
		Name:      name,
		Email:     email,
		Phone:     phone,
		Status:    entity.PartnerStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, partner); err != nil {
		return nil, err
	}

	return partner, nil
}

func (s *partnerUsecase) GetPartner(ctx context.Context, id string) (*entity.Partner, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *partnerUsecase) ListPartners(ctx context.Context) ([]*entity.Partner, error) {
	return s.repo.List(ctx)
}

func (s *partnerUsecase) UpdatePartner(ctx context.Context, id string, name, email, phone string, status entity.PartnerStatus) (*entity.Partner, error) {
	partner, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if partner == nil {
		return nil, errors.New("partner not found")
	}

	partner.Name = name
	partner.Email = email
	partner.Phone = phone
	partner.Status = status
	partner.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, partner); err != nil {
		return nil, err
	}

	return partner, nil
}

func (s *partnerUsecase) DeletePartner(ctx context.Context, id string) error {
	partner, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if partner == nil {
		return errors.New("partner not found")
	}

	partner.Status = entity.PartnerStatusInactive
	partner.UpdatedAt = time.Now()

	return s.repo.Update(ctx, partner)
}
