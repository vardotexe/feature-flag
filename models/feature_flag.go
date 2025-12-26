package models

import "time"

type FeatureFlag struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Status       bool      `json:"status"`
	AllowedUsers []string  `json:"allowed_users"`
	Percentage   int       `json:"percentage"`
	CreatedAt    time.Time `json:"created_at"`
}
