package model

import "time"

type ShortUrl struct {
	Code     string    `json:"code"`
	Url      string    `json:"url"`
	CreateAt time.Time `json:"create_at,omitempty"`
}
