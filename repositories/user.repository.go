package repositories

import (
	"context"
	"time"

	"github.com/mxnuchim/go-crud/config"
	"github.com/mxnuchim/go-crud/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)


type UserRepository struct{}

func (r *UserRepository) collection() *mongo.Collection {
	return config.GetCollection("users")
}

func (r *UserRepository) FindAll() ([]models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.collection().Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	var users []models.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}


func (r *UserRepository) FindByID(id primitive.ObjectID) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var user models.User
	err := r.collection().
		FindOne(ctx, bson.M{"_id": id}).
		Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}


func (r *UserRepository) Create(user *models.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.collection().InsertOne(ctx, user)
	return err
}


func (r *UserRepository) Update(id primitive.ObjectID, user *models.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.collection().UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": user},
	)

	return err
}


func (r *UserRepository) Delete(id primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.collection().DeleteOne(ctx, bson.M{"_id": id})
	return err
}


