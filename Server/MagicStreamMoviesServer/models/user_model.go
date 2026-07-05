package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID            bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserID        string        `bson:"user_id" json:"user_id"`
	FirstName     string        `json:"first_name" bson:"first_name" validate:"required,min=2,max=100"`
	LastName      string        `json:"last_name" bson:"last_name" validate:"required,min=2,max=100"`
	Email         string        `json:"email" bson:"email" validate:"required,email"`
	Password      string        `json:"password" bson:"password" validate:"required,min=6"`
	Role          string        `json:"role" bson:"role" validate:"oneof=ADMIN USER"`
	CreatedAt     time.Time     `json:"created_at" bson:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at" bson:"updated_at"`
	Token         string        `json:"token" bson:"token"`
	RefereshToken string        `json:"refresh_token" bson:"refresh_token"`
	//Genre can be automatically included as they belong to the same package
	FovuriteGenres []Genre `bson:"favourite_genres" json:"favourite_genres" validate:"required,dive"`
}

// bson not needed as it doesn't relate directly to a mongodb database
type UserLogin struct {
	Email    string `json:"email"  validate:"required,email"`
	Password string `json:"password"  validate:"required,min=6"`
}

// this model is a DTO-data transfer object, send data b/w layers such as frontend and backend
type UserResponse struct {
	UserID    string `json:"user_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	//http - only cookie
	Token           string  `json:"token"`
	RefreshToken    string  `json:"refresh_token"`
	FavouriteGenres []Genre `json:"favourite_genres"`
}
