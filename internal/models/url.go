package models

import "time"

type URL struct {
ID          uint64    `json:"id"`
OriginalURL string    `json:"original_url"`
ShortCode   string    `json:"short_code"`
CreatedAt   time.Time `json:"created_at"`
}
