package model

import (
	"time"
)

type URL struct {
	ID          string	`json:"id" bson:"_id,omitempty"`
	OriginalURL string	`json:"original_url" bson:"original_url"`
	ShortenedUrl   string	`json:"shortened_url" bson:"shortened_url"`
	OwnerID     string 	`json:"owner_id,omitempty" bson:"owner_id,omitempty"`
	ClickCount  int64	`json:"click_count" bson:"click_count"`
	CreatedAt   time.Time	`json:"created_at" bson:"created_at"`
}
