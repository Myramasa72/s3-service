package domain

import "time"

type Image struct {
	Name       string    `json:"name"`
	Size       int       `json:"size"`
	Path       string    `json:"path"`
	UploadedAt time.Time `json:"uploaded_at"`
}
