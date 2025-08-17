package controllers

import (
	"fmt"
	"net/http"

	"myblog/config"
	"myblog/models"

	"github.com/gin-gonic/gin"
)

// 获取当前用户的统计数据和完整信息
func GetUserStats(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	u := user.(models.User)

	var articleCount int64
	var categoryCount int64
	var tagCount int64

	// 统计当前用户的文章数量
	config.DB.Model(&models.Article{}).Where("author_id = ?", u.ID).Count(&articleCount)

	// 统计当前用户使用的分类数量（通过文章关联）
	var userCategories []uint
	config.DB.Model(&models.Article{}).
		Where("author_id = ? AND category_id IS NOT NULL", u.ID).
		Distinct("category_id").
		Pluck("category_id", &userCategories)
	categoryCount = int64(len(userCategories))

	// 统计当前用户使用的标签数量（通过文章关联）
	var userTags []uint
	config.DB.Table("article_tags").
		Joins("JOIN articles ON article_tags.article_id = articles.id").
		Where("articles.author_id = ?", u.ID).
		Distinct("article_tags.tag_id").
		Pluck("article_tags.tag_id", &userTags)
	tagCount = int64(len(userTags))

	// 返回完整的用户信息和统计数据
	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":          u.ID,
			"username":    u.Username,
			"email":       u.Email,
			"nickname":    u.Nickname,
			"description": u.Description,
			"avatar":      u.Avatar,
			"bio":         u.Bio,
			"signature":   u.Signature,
			"github":      u.GitHub,
			"music":       u.Music,
			"bilibili":    u.Bilibili,
			"role":        u.Role,
			"created_at":  u.CreatedAt,
		},
		"stats": gin.H{
			"user_id":        u.ID,
			"username":       u.Username,
			"article_count":  articleCount,
			"category_count": categoryCount,
			"tag_count":      tagCount,
		},
	})
}

// 获取网站总体统计数据（保留用于其他用途）
func GetSiteStats(c *gin.Context) {
	var articleCount int64
	var categoryCount int64
	var tagCount int64

	// 统计文章数量
	config.DB.Model(&models.Article{}).Count(&articleCount)

	// 统计分类数量
	config.DB.Model(&models.Category{}).Count(&categoryCount)

	// 统计标签数量
	config.DB.Model(&models.Tag{}).Count(&tagCount)

	c.JSON(http.StatusOK, gin.H{
		"article_count":  articleCount,
		"category_count": categoryCount,
		"tag_count":      tagCount,
	})
}

// 获取管理员用户信息（用于首页显示）
func GetAdminProfile(c *gin.Context) {
	var admin models.User
	if err := config.DB.Where("role = ?", "admin").First(&admin).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Admin user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"admin": admin.ToResponse(),
	})
}

// 获取当前登录用户信息
func GetUserProfile(c *gin.Context) {
	cur_user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}
	fmt.Println("Current_user:", cur_user)
	// 确保cur_user是models.User类型
	curUser, ok := cur_user.(models.User)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}
	fmt.Println("Current user:", curUser)

	var user models.User
	if err := config.DB.Where("username = ?", curUser.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user.ToResponse(),
	})
}

// func printStructFields(obj interface{}) {
// 	val := reflect.ValueOf(obj)
// 	typ := reflect.TypeOf(obj)

// 	for i := 0; i < val.NumField(); i++ {
// 		fmt.Printf("%s: %v\n", typ.Field(i).Name, val.Field(i).Interface())
// 	}
// }
