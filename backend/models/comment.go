package models

import (
	"time"
)

type Comment struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	ArticleID uint      `json:"article_id" gorm:"not null"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	ParentID  *uint     `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联
	Article Article   `json:"article" gorm:"foreignKey:ArticleID"`
	User    User      `json:"user" gorm:"foreignKey:UserID"`
	Parent  *Comment  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Replies []Comment `json:"replies,omitempty" gorm:"foreignKey:ParentID"`
}

type CommentResponse struct {
	ID        uint              `json:"id"`
	Content   string            `json:"content"`
	ArticleID uint              `json:"article_id"`
	User      UserResponse      `json:"user"`
	ParentID  *uint             `json:"parent_id"`
	Replies   []CommentResponse `json:"replies,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type CreateCommentRequest struct {
	Content   string `json:"content" binding:"required"`
	ArticleID uint   `json:"article_id" binding:"required"`
	ParentID  *uint  `json:"parent_id"`
}

type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required"`
}

func (c *Comment) ToResponse() CommentResponse {
	replies := make([]CommentResponse, len(c.Replies))
	for i, reply := range c.Replies {
		replies[i] = reply.ToResponse()
	}

	return CommentResponse{
		ID:        c.ID,
		Content:   c.Content,
		ArticleID: c.ArticleID,
		User:      c.User.ToResponse(),
		ParentID:  c.ParentID,
		Replies:   replies,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}
