package models

import (
	"fmt"
)

type TabType string

const (
	GuitarTab TabType = "guitar"
	BassTab   TabType = "bass"
)

func (tt TabType) Validate() error {
	switch tt {
	case GuitarTab, BassTab:
		return nil // Valid
	default:
		return fmt.Errorf("invalid tab type: %s", tt)
	}
}

type Tab struct {
	ID string `json:"id" db:"id" gorm:"primaryKey"`

	URL string `json:"url" db:"url"`

	Title string `json:"title" db:"title"`

	Artist string `json:"artist" db:"artist"`

	Type TabType `json:"type" db:"type"`

	Category string `json:"category" db:"category"`

	IsFavorite bool `json:"is_favorite" db:"is_favorite"`
}
