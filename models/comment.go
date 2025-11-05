package models

import "time"

type Comment struct {
	ID        string    `json:"id"`
	NewsID    string    `json:"news_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
	Approved  bool      `json:"approved"`
}

type CommentRequest struct {
	NewsID string `json:"news_id"`
	Text   string `json:"text"`
}
