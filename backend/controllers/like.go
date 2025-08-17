package controllers

import (
	"net/http"
	"strconv"

	"myblog/config"
	"myblog/models"

	"github.com/gin-gonic/gin"
)

// 点赞文章
func LikeArticle(c *gin.Context) {
	user, _ := c.Get("user")
	currentUser := user.(models.User)

	var req models.CreateLikeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查文章是否存在
	var article models.Article
	if err := config.DB.First(&article, req.ArticleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	// 检查是否已经点赞
	var existingLike models.Like
	if err := config.DB.Where("user_id = ? AND article_id = ?", currentUser.ID, req.ArticleID).First(&existingLike).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Already liked this article"})
		return
	}

	// 创建点赞记录
	like := models.Like{
		UserID:    currentUser.ID,
		ArticleID: req.ArticleID,
	}

	if err := config.DB.Create(&like).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to like article"})
		return
	}

	// 更新文章的点赞数
	newLikeCount := article.LikeCount + 1
	config.DB.Model(&article).Update("like_count", newLikeCount)

	// 重新获取更新后的文章数据
	config.DB.First(&article, req.ArticleID)

	c.JSON(http.StatusCreated, gin.H{
		"message":   "Article liked successfully",
		"like":      like.ToResponse(),
		"new_count": article.LikeCount,
	})
}

// 取消点赞
func UnlikeArticle(c *gin.Context) {
	user, _ := c.Get("user")
	currentUser := user.(models.User)

	articleIDStr := c.Param("articleId")
	articleID, err := strconv.ParseUint(articleIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid article ID"})
		return
	}

	// 检查文章是否存在
	var article models.Article
	if err := config.DB.First(&article, articleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	// 查找并删除点赞记录
	var like models.Like
	if err := config.DB.Where("user_id = ? AND article_id = ?", currentUser.ID, articleID).First(&like).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Like not found"})
		return
	}

	if err := config.DB.Delete(&like).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlike article"})
		return
	}

	// 更新文章的点赞数
	if article.LikeCount > 0 {
		newLikeCount := article.LikeCount - 1
		config.DB.Model(&article).Update("like_count", newLikeCount)
	}

	// 重新获取更新后的文章数据
	config.DB.First(&article, articleID)

	c.JSON(http.StatusOK, gin.H{
		"message":   "Article unliked successfully",
		"new_count": article.LikeCount,
	})
}

// 获取文章的点赞状态
func GetLikeStatus(c *gin.Context) {
	articleIDStr := c.Param("articleId")
	articleID, err := strconv.ParseUint(articleIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid article ID"})
		return
	}

	// 获取文章点赞数 - 使用原始SQL查询确保获取最新数据
	var likeCount int
	err = config.DB.Raw("SELECT like_count FROM articles WHERE id = ?", uint(articleID)).Scan(&likeCount).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get like count"})
		return
	}

	// 检查用户是否登录
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusOK, gin.H{
			"liked": false,
			"count": likeCount,
		})
		return
	}

	currentUser := user.(models.User)

	// 检查是否已点赞
	var like models.Like
	isLiked := config.DB.Where("user_id = ? AND article_id = ?", currentUser.ID, articleID).First(&like).Error == nil

	c.JSON(http.StatusOK, gin.H{
		"liked": isLiked,
		"count": likeCount,
	})
}

// 获取文章的点赞用户列表
func GetArticleLikes(c *gin.Context) {
	articleIDStr := c.Param("articleId")
	articleID, err := strconv.ParseUint(articleIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid article ID"})
		return
	}

	var likes []models.Like
	if err := config.DB.Where("article_id = ?", articleID).
		Preload("User").
		Order("created_at DESC").
		Find(&likes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch likes"})
		return
	}

	responses := make([]models.LikeResponse, len(likes))
	for i, like := range likes {
		responses[i] = like.ToResponse()
	}

	c.JSON(http.StatusOK, gin.H{
		"likes": responses,
		"count": len(responses),
	})
}
