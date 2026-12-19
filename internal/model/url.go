package model

import (
	"time"
)

type URL struct {
	ID          string	`json:"id" bson:"_id,omitempty"`
	OriginalURL string	`json:"original_url" bson:"original_url"`
	ShortendUrl   string	`json:"short_code" bson:"short_code"`
	OwnerID     string 	`json:"owner_id,omitempty" bson:"owner_id,omitempty"`
	ClickCount  int64	`json:"click_count" bson:"click_count"`
	CreatedAt   time.Time	`json:"created_at" bson:"created_at"`
}
