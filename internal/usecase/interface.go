package usecase

import (
	"context"
	"partner-service/internal/domain/entity"
)

type PartnerUsecase interface {
	CreatePartner(ctx context.Context, name, email, phone string) (*entity.Partner, error)
	GetPartner(ctx context.Context, id string) (*entity.Partner, error)
	ListPartners(ctx context.Context) ([]*entity.Partner, error)
	UpdatePartner(ctx context.Context, id string, name, email, phone string, status entity.PartnerStatus) (*entity.Partner, error)
	DeletePartner(ctx context.Context, id string) error
}

type MessageTemplateUsecase interface {
	Create(ctx context.Context, template *entity.MessageTemplate) error
	GetByID(ctx context.Context, id string) (*entity.MessageTemplate, error)
	GetByCompany(ctx context.Context, companyID string) ([]*entity.MessageTemplate, error)
	Update(ctx context.Context, template *entity.MessageTemplate) error
	Delete(ctx context.Context, id string) error
}
