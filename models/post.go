package models

import "time"

type Post struct {
	ID           string
	UserID       string
	Title        string
	Content      string
	ImagePath    string
	Author       string
	CreatedAt    time.Time
	Categories   []Category
	LikeCount    int
	DislikeCount int
}
