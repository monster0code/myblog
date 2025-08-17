package models

import (
	"time"
)

type Article struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Title      string    `json:"title" gorm:"not null"`
	Content    string    `json:"content" gorm:"type:longtext;not null"`
	Summary    string    `json:"summary"`
	CoverImage string    `json:"cover_image"`
	AuthorID   uint      `json:"author_id" gorm:"not null"`
	CategoryID *uint     `json:"category_id"`
	Status     string    `json:"status" gorm:"default:'draft'"`
	ViewCount  int       `json:"view_count" gorm:"default:0"`
	LikeCount  int       `json:"like_count" gorm:"default:0"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// 关联
	Author   User      `json:"author" gorm:"foreignKey:AuthorID"`
	Category *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Tags     []Tag     `json:"tags,omitempty" gorm:"many2many:article_tags;"`
	Comments []Comment `json:"comments,omitempty" gorm:"foreignKey:ArticleID"`
}

type ArticleResponse struct {
	ID         uint              `json:"id"`
	Title      string            `json:"title"`
	Content    string            `json:"content"`
	Summary    string            `json:"summary"`
	CoverImage string            `json:"cover_image"`
	Author     UserResponse      `json:"author"`
	Category   *CategoryResponse `json:"category,omitempty"`
	Tags       []TagResponse     `json:"tags"`
	Comments   []CommentResponse `json:"comments,omitempty"`
	Status     string            `json:"status"`
	ViewCount  int               `json:"view_count"`
	LikeCount  int               `json:"like_count"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

type CreateArticleRequest struct {
	Title      string `json:"title" binding:"required"`
	Content    string `json:"content" binding:"required"`
	Summary    string `json:"summary"`
	CoverImage string `json:"cover_image"`
	CategoryID *uint  `json:"category_id"`
	TagIDs     []uint `json:"tag_ids"`
	Status     string `json:"status"`
}

type UpdateArticleRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	Summary    string `json:"summary"`
	CoverImage string `json:"cover_image"`
	CategoryID *uint  `json:"category_id"`
	TagIDs     []uint `json:"tag_ids"`
	Status     string `json:"status"`
}

func (a *Article) ToResponse() ArticleResponse {
	tags := make([]TagResponse, len(a.Tags))
	for i, tag := range a.Tags {
		tags[i] = tag.ToResponse()
	}

	comments := make([]CommentResponse, len(a.Comments))
	for i, comment := range a.Comments {
		comments[i] = comment.ToResponse()
	}

	var category *CategoryResponse
	if a.Category != nil {
		c := a.Category.ToResponse()
		category = &c
	}

	return ArticleResponse{
		ID:         a.ID,
		Title:      a.Title,
		Content:    a.Content,
		Summary:    a.Summary,
		CoverImage: a.CoverImage,
		Author:     a.Author.ToResponse(),
		Category:   category,
		Tags:       tags,
		Comments:   comments,
		Status:     a.Status,
		ViewCount:  a.ViewCount,
		LikeCount:  a.LikeCount,
		CreatedAt:  a.CreatedAt,
		UpdatedAt:  a.UpdatedAt,
	}
}
