package link

import (
		"fmt"
    "context"
    "time"
    "go.mongodb.org/mongo-driver/v2/bson"
    "go.mongodb.org/mongo-driver/v2/mongo"
    "go.mongodb.org/mongo-driver/v2/mongo/options"
    "go.mongodb.org/mongo-driver/v2/mongo/readpref"
	   
)

type Repository interface {
	repository *mongo.repository
}

type NewRepository(db repository)



