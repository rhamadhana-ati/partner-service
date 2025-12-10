package repository

import (
	"context"

	"partner-service/internal/domain/entity"
)

// MessageTemplateRepository defines the interface for message template operations
type MessageTemplateRepository interface {
	// Core CRUD operations
	Create(ctx context.Context, template *entity.MessageTemplate) error
	GetByID(ctx context.Context, id string) (*entity.MessageTemplate, error)
	Update(ctx context.Context, template *entity.MessageTemplate) error
	Delete(ctx context.Context, id string) error

	// Template-specific queries by COMPANY
	GetTemplateByReminderTypeAndCompany(ctx context.Context, companyID string, reminderType entity.ReminderType) (*entity.MessageTemplate, error)
	GetAllActiveTemplatesByCompany(ctx context.Context, companyID string) ([]*entity.MessageTemplate, error)
	GetTemplatesByCompanyAndVersion(ctx context.Context, companyID string, version string) ([]*entity.MessageTemplate, error)

	// Template-specific queries
	GetTemplateByReminderType(ctx context.Context, reminderType entity.ReminderType) (*entity.MessageTemplate, error)
	GetAllActiveTemplates(ctx context.Context) ([]*entity.MessageTemplate, error)
	GetTemplatesByVersion(ctx context.Context, version string) ([]*entity.MessageTemplate, error)

	// Template management
	ActivateTemplate(ctx context.Context, id string) error
	DeactivateTemplate(ctx context.Context, id string) error
	GetTemplateVersions(ctx context.Context, reminderType entity.ReminderType) ([]*entity.MessageTemplate, error)

	// Content operations
	UpdateTemplateContent(ctx context.Context, id, newContent string) error
	ValidateTemplate(ctx context.Context, template *entity.MessageTemplate) error

	// Metadata operations
	UpdateTemplateMetadata(ctx context.Context, id string, metadata map[string]interface{}) error
	GetTemplatesByMetadata(ctx context.Context, key, value string) ([]*entity.MessageTemplate, error)

	// Search and filtering
	SearchTemplates(ctx context.Context, searchTerm string) ([]*entity.MessageTemplate, error)
	GetTemplatesCreatedAfter(ctx context.Context, timestamp string) ([]*entity.MessageTemplate, error)
}
