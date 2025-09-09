package model

import "time"

type Url struct {
	Id          int       `json:"id"`
	OriginalUrl string    `json:"original_url"`
	ShortCode   string    `json:"short_code"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiryTime  time.Time `json:"expiry_time"`
	Clicks      int       `json:"clicks"`
}
