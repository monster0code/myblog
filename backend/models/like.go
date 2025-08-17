package models

import (
	"time"
)

type Like struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	ArticleID uint      `json:"article_id" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联
	User    User    `json:"user" gorm:"foreignKey:UserID"`
	Article Article `json:"article" gorm:"foreignKey:ArticleID"`
}

type LikeResponse struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	ArticleID uint      `json:"article_id"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateLikeRequest struct {
	ArticleID uint `json:"article_id" binding:"required"`
}

func (l *Like) ToResponse() LikeResponse {
	return LikeResponse{
		ID:        l.ID,
		UserID:    l.UserID,
		ArticleID: l.ArticleID,
		CreatedAt: l.CreatedAt,
	}
}
