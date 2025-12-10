package usecase

import (
	"context"
	"errors"

	"partner-service/internal/domain/entity"
	"partner-service/internal/domain/repository"
)

type messageTemplateUsecase struct {
	messageTemplateRepo repository.MessageTemplateRepository
	partnerRepo         repository.PartnerRepository
}

func NewMessageTemplateUsecase(mtRepo repository.MessageTemplateRepository, pRepo repository.PartnerRepository) MessageTemplateUsecase {
	return &messageTemplateUsecase{
		messageTemplateRepo: mtRepo,
		partnerRepo:         pRepo,
	}
}

func (u *messageTemplateUsecase) Create(ctx context.Context, template *entity.MessageTemplate) error {
	// Validate Partner (Company) exists
	_, err := u.partnerRepo.GetByID(ctx, template.CompanyID)
	if err != nil {
		return errors.New("invalid company/partner id")
	}

	return u.messageTemplateRepo.Create(ctx, template)
}

func (u *messageTemplateUsecase) GetByID(ctx context.Context, id string) (*entity.MessageTemplate, error) {
	return u.messageTemplateRepo.GetByID(ctx, id)
}

func (u *messageTemplateUsecase) GetByCompany(ctx context.Context, companyID string) ([]*entity.MessageTemplate, error) {
	return u.messageTemplateRepo.GetAllActiveTemplatesByCompany(ctx, companyID)
}

func (u *messageTemplateUsecase) Update(ctx context.Context, template *entity.MessageTemplate) error {
	return u.messageTemplateRepo.Update(ctx, template)
}

func (u *messageTemplateUsecase) Delete(ctx context.Context, id string) error {
	return u.messageTemplateRepo.Delete(ctx, id)
}
