package repository

import (
	"context"
	"partner-service/internal/domain/entity"
)

type PartnerRepository interface {
	Create(ctx context.Context, partner *entity.Partner) error
	GetByID(ctx context.Context, id string) (*entity.Partner, error)
	List(ctx context.Context) ([]*entity.Partner, error)
	Update(ctx context.Context, partner *entity.Partner) error
	Delete(ctx context.Context, id string) error
}
