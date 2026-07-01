package models

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Genre struct {
	GenreID   int    `bson:"genre_id" json:"genre_id" validate:"required"`
	GenreName string `bson:"genre_name" json:"genre_name" validate:"required,min=2,max=100"`
}

type Ranking struct {
	RankingValue int    `bson:"ranking_value" json:"ranking_value" vladiate:"required"`
	RankingName  string `bson:"ranking_name" json:"ranking_name" validate:"required"` //oneof=Excellent Good Okay Bad Terrible , this allows only one of these , wasn't used cause we ewant it to be spectrum if required.
}

// `bson:"..."` tags tell the MongoDB driver exactly what to name the columns
// `json:"..."` tags tell your web server how to format the data when sending it to a frontend.
type Movie struct {
	//omitempty adds a unique identifier to it, also no _ before id in jSON IN as react(frontend) don't really expect it
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"` //below escape
	ImdbID      string        `bson:"imdb_id" json:"imdb_id" validate:"required"`
	Title       string        `bson:"title" json:"title" validate:"required,min=2,max=500"`   //atleast 2 char and at max 500 characters
	PosterPath  string        `bson:"poster_path" json:"poster_path" validate:"required,url"` //should be valid url for path here
	YoutubeID   string        `bson:"youtube_id" json:"youtube_id" validate:"required"`
	Genre       []Genre       `bson:"genre" json:"genre" validate:"required,dive"` // dive ensures nested validation, [] creates a dynamically sized array
	AdminReview string        `bson:"admin_Review" json:"admin_review"`
	Ranking     Ranking       `bson:"ranking" json:"ranking" validate:"required"`
}
