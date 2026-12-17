package model

type Counter struct {
	ID     string `json:"id" bson:"_id,omitempty"`
	LastID int64  `json:"last_id" bson:"last_id"`
}