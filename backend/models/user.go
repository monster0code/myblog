package models

import (
	"time"
)

type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Username     string    `json:"username" gorm:"unique;not null"`
	Email        string    `json:"email" gorm:"unique;not null"`
	PasswordHash string    `json:"-" gorm:"not null"`
	Avatar       string    `json:"avatar"`
	Bio          string    `json:"bio"`
	Signature    string    `json:"signature"`   // 个人签名（用于公告栏）
	Nickname     string    `json:"nickname"`    // 昵称（用于个人简介）
	Description  string    `json:"description"` // 个人描述
	GitHub       string    `json:"github"`      // GitHub链接
	RSS          string    `json:"rss"`         // RSS链接
	Music        string    `json:"music"`       // 音乐链接
	Bilibili     string    `json:"bilibili"`    // Bilibili链接
	Role         string    `json:"role" gorm:"default:'user'"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// 关联
	Articles []Article `json:"articles,omitempty" gorm:"foreignKey:AuthorID"`
	Comments []Comment `json:"comments,omitempty" gorm:"foreignKey:UserID"`
}

type UserResponse struct {
	ID          uint      `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	Avatar      string    `json:"avatar"`
	Bio         string    `json:"bio"`
	Signature   string    `json:"signature"`
	Nickname    string    `json:"nickname"`
	Description string    `json:"description"`
	GitHub      string    `json:"github"`
	RSS         string    `json:"rss"`
	Music       string    `json:"music"`
	Bilibili    string    `json:"bilibili"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:          u.ID,
		Username:    u.Username,
		Email:       u.Email,
		Avatar:      u.Avatar,
		Bio:         u.Bio,
		Signature:   u.Signature,
		Nickname:    u.Nickname,
		Description: u.Description,
		GitHub:      u.GitHub,
		RSS:         u.RSS,
		Music:       u.Music,
		Bilibili:    u.Bilibili,
		Role:        u.Role,
		CreatedAt:   u.CreatedAt,
	}
}
