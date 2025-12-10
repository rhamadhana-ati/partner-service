package persistence

import (
	"context"
	"errors"
	"time"

	"partner-service/internal/domain/entity"
	"partner-service/internal/domain/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type messageTemplateRepository struct {
	collection *mongo.Collection
}

func NewMessageTemplateRepository(db *mongo.Database) repository.MessageTemplateRepository {
	return &messageTemplateRepository{
		collection: db.Collection("message_templates"),
	}
}

func (r *messageTemplateRepository) Create(ctx context.Context, template *entity.MessageTemplate) error {
	if template.ID.IsZero() {
		template.ID = primitive.NewObjectID()
	}
	template.CreatedAt = time.Now()
	template.UpdatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, template)
	return err
}

func (r *messageTemplateRepository) GetByID(ctx context.Context, id string) (*entity.MessageTemplate, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	var template entity.MessageTemplate
	filter := bson.M{"_id": objID}
	err = r.collection.FindOne(ctx, filter).Decode(&template)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

func (r *messageTemplateRepository) Update(ctx context.Context, template *entity.MessageTemplate) error {
	template.UpdatedAt = time.Now()
	filter := bson.M{"_id": template.ID}
	update := bson.M{"$set": template}
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *messageTemplateRepository) Delete(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id")
	}
	filter := bson.M{"_id": objID}
	_, err = r.collection.DeleteOne(ctx, filter)
	return err
}

// Queries by Company
func (r *messageTemplateRepository) GetTemplateByReminderTypeAndCompany(ctx context.Context, companyID string, reminderType entity.ReminderType) (*entity.MessageTemplate, error) {
	filter := bson.M{
		"companyId":    companyID,
		"reminderType": reminderType,
		"isActive":     true,
	}
	// Sort by version descending to get latest? Assuming latest created for now.
	opts := options.FindOne().SetSort(bson.M{"version": -1}) // naive check
	var template entity.MessageTemplate
	err := r.collection.FindOne(ctx, filter, opts).Decode(&template)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

func (r *messageTemplateRepository) GetAllActiveTemplatesByCompany(ctx context.Context, companyID string) ([]*entity.MessageTemplate, error) {
	filter := bson.M{
		"companyId": companyID,
		"isActive":  true,
	}
	return r.findMany(ctx, filter)
}

func (r *messageTemplateRepository) GetTemplatesByCompanyAndVersion(ctx context.Context, companyID string, version string) ([]*entity.MessageTemplate, error) {
	filter := bson.M{
		"companyId": companyID,
		"version":   version,
	}
	return r.findMany(ctx, filter)
}

// General Queries
func (r *messageTemplateRepository) GetTemplateByReminderType(ctx context.Context, reminderType entity.ReminderType) (*entity.MessageTemplate, error) {
	filter := bson.M{
		"reminderType": reminderType,
		"isActive":     true,
	}
	var template entity.MessageTemplate
	err := r.collection.FindOne(ctx, filter).Decode(&template)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

func (r *messageTemplateRepository) GetAllActiveTemplates(ctx context.Context) ([]*entity.MessageTemplate, error) {
	filter := bson.M{"isActive": true}
	return r.findMany(ctx, filter)
}

func (r *messageTemplateRepository) GetTemplatesByVersion(ctx context.Context, version string) ([]*entity.MessageTemplate, error) {
	filter := bson.M{"version": version}
	return r.findMany(ctx, filter)
}

// Management
func (r *messageTemplateRepository) ActivateTemplate(ctx context.Context, id string) error {
	return r.setField(ctx, id, "isActive", true)
}

func (r *messageTemplateRepository) DeactivateTemplate(ctx context.Context, id string) error {
	return r.setField(ctx, id, "isActive", false)
}

func (r *messageTemplateRepository) GetTemplateVersions(ctx context.Context, reminderType entity.ReminderType) ([]*entity.MessageTemplate, error) {
	filter := bson.M{"reminderType": reminderType}
	return r.findMany(ctx, filter)
}

func (r *messageTemplateRepository) UpdateTemplateContent(ctx context.Context, id, newContent string) error {
	return r.setField(ctx, id, "templateContent", newContent)
}

func (r *messageTemplateRepository) ValidateTemplate(ctx context.Context, template *entity.MessageTemplate) error {
	// Logic to validate distinctness? For now valid.
	return nil
}

func (r *messageTemplateRepository) UpdateTemplateMetadata(ctx context.Context, id string, metadata map[string]interface{}) error {
	return r.setField(ctx, id, "metadata", metadata)
}

func (r *messageTemplateRepository) GetTemplatesByMetadata(ctx context.Context, key, value string) ([]*entity.MessageTemplate, error) {
	// Flattened key search? Or just simple
	filter := bson.M{"metadata." + key: value}
	return r.findMany(ctx, filter)
}

func (r *messageTemplateRepository) SearchTemplates(ctx context.Context, searchTerm string) ([]*entity.MessageTemplate, error) {
	filter := bson.M{
		"templateName": bson.M{"$regex": searchTerm, "$options": "i"},
	}
	return r.findMany(ctx, filter)
}

func (r *messageTemplateRepository) GetTemplatesCreatedAfter(ctx context.Context, timestamp string) ([]*entity.MessageTemplate, error) {
	t, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"createdAt": bson.M{"$gt": t}}
	return r.findMany(ctx, filter)
}

// Internal help
func (r *messageTemplateRepository) findMany(ctx context.Context, filter interface{}) ([]*entity.MessageTemplate, error) {
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var templates []*entity.MessageTemplate
	if err := cursor.All(ctx, &templates); err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *messageTemplateRepository) setField(ctx context.Context, id string, field string, value interface{}) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id")
	}
	filter := bson.M{"_id": objID}
	update := bson.M{"$set": bson.M{field: value, "updatedAt": time.Now()}}
	_, err = r.collection.UpdateOne(ctx, filter, update)
	return err
}
