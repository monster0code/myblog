package controllers

import (
	"net/http"
	"strconv"

	"myblog/config"
	"myblog/models"

	"github.com/gin-gonic/gin"
)

type CreateCommentRequest struct {
	Content   string `json:"content" binding:"required"`
	ArticleID uint   `json:"article_id" binding:"required"`
	ParentID  *uint  `json:"parent_id"`
}

func CreateComment(c *gin.Context) {
	user, _ := c.Get("user")
	currentUser := user.(models.User)

	var req CreateCommentRequest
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

	comment := models.Comment{
		Content:   req.Content,
		UserID:    currentUser.ID,
		ArticleID: req.ArticleID,
		ParentID:  req.ParentID,
	}

	if err := config.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create comment"})
		return
	}

	// 重新加载关联数据
	config.DB.Preload("User").Preload("Replies.User").First(&comment, comment.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Comment created successfully",
		"comment": comment,
	})
}

func GetComments(c *gin.Context) {
	articleID := c.Param("articleId")
	id, err := strconv.ParseUint(articleID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid article ID"})
		return
	}

	var comments []models.Comment
	if err := config.DB.Where("article_id = ? AND parent_id IS NULL", id).
		Preload("User").Preload("Replies.User").
		Order("created_at DESC").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch comments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"comments": comments})
}

func DeleteComment(c *gin.Context) {
	commentIDStr := c.Param("id")
	user, _ := c.Get("user")
	currentUser := user.(models.User)

	// 转换commentID为uint
	commentID, err := strconv.ParseUint(commentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid comment ID"})
		return
	}

	var comment models.Comment
	if err := config.DB.First(&comment, commentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Comment not found"})
		return
	}

	// 检查权限
	if comment.UserID != currentUser.ID && currentUser.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}

	// 递归删除所有子评论
	if err := deleteCommentAndReplies(uint(commentID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete comment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Comment deleted successfully"})
}

// 递归删除评论及其所有子评论
func deleteCommentAndReplies(commentID uint) error {
	// 先删除所有子评论
	var childComments []models.Comment
	if err := config.DB.Where("parent_id = ?", commentID).Find(&childComments).Error; err != nil {
		return err
	}

	// 递归删除每个子评论
	for _, child := range childComments {
		if err := deleteCommentAndReplies(child.ID); err != nil {
			return err
		}
	}

	// 最后删除当前评论
	return config.DB.Delete(&models.Comment{}, commentID).Error
}
