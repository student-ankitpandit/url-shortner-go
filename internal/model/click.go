package model

import (
	"time"
)

type Click struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	ShortCode string    `json:"short_code" bson:"short_code"`
	ClickedAt time.Time `json:"clicked_at" bson:"clicked_at"`
}
