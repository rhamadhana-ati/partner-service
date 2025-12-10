package persistence

import (
	"context"
	"errors"

	"partner-service/internal/domain/entity"
	"partner-service/internal/domain/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type partnerRepository struct {
	collection *mongo.Collection
}

func NewPartnerRepository(db *mongo.Database) repository.PartnerRepository {
	return &partnerRepository{
		collection: db.Collection("partners"),
	}
}

func (r *partnerRepository) Create(ctx context.Context, partner *entity.Partner) error {
	_, err := r.collection.InsertOne(ctx, partner)
	return err
}

func (r *partnerRepository) GetByID(ctx context.Context, id string) (*entity.Partner, error) {
	var partner entity.Partner
	filter := bson.M{"_id": id}
	err := r.collection.FindOne(ctx, filter).Decode(&partner)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil // Or return a specific ErrNotFound
		}
		return nil, err
	}
	return &partner, nil
}

func (r *partnerRepository) List(ctx context.Context) ([]*entity.Partner, error) {
	var partners []*entity.Partner
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &partners); err != nil {
		return nil, err
	}
	return partners, nil
}

func (r *partnerRepository) Update(ctx context.Context, partner *entity.Partner) error {
	filter := bson.M{"_id": partner.ID}
	update := bson.M{"$set": partner}
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *partnerRepository) Delete(ctx context.Context, id string) error {
	filter := bson.M{"_id": id}
	_, err := r.collection.DeleteOne(ctx, filter)
	return err
}
