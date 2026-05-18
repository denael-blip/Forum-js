package models

import "time"

type Comment struct {
	ID           string
	PostID       string
	UserID       string
	Author       string
	Content      string
	CreatedAt    time.Time
	LikeCount    int
	DislikeCount int
	CanDelete    bool
}
