package controllers

import (
	"net/http"
	"strconv"

	"myblog/config"
	"myblog/models"

	"github.com/gin-gonic/gin"
)

func GetArticles(c *gin.Context) {
	var articles []models.Article
	query := config.DB.Preload("Author").Preload("Category").Preload("Tags")

	// 分页
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// 搜索
	if search := c.Query("search"); search != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 分类过滤
	if categoryID := c.Query("category_id"); categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	// 标签过滤
	if tagID := c.Query("tag_id"); tagID != "" {
		query = query.Joins("JOIN article_tags ON articles.id = article_tags.article_id").
			Where("article_tags.tag_id = ?", tagID)
	}

	// 只显示已发布的文章
	query = query.Where("status = ?", "published")

	var total int64
	query.Model(&models.Article{}).Count(&total)

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&articles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch articles"})
		return
	}

	responses := make([]models.ArticleResponse, len(articles))
	for i, article := range articles {
		responses[i] = article.ToResponse()
	}

	c.JSON(http.StatusOK, gin.H{
		"articles": responses,
		"total":    total,
		"page":     page,
		"limit":    limit,
	})
}

// 递归加载嵌套回复
func loadNestedReplies(comment *models.Comment) {
	// 预加载当前评论的回复
	if err := config.DB.Where("parent_id = ?", comment.ID).
		Preload("User").
		Order("created_at ASC").Find(&comment.Replies).Error; err != nil {
		return
	}

	// 递归加载每个回复的子回复
	for i := range comment.Replies {
		loadNestedReplies(&comment.Replies[i])
	}
}

func GetArticle(c *gin.Context) {
	id := c.Param("id")

	var article models.Article
	if err := config.DB.Preload("Author").Preload("Category").Preload("Tags").
		Preload("Comments.User").Preload("Comments.Replies.User").
		First(&article, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	// 过滤评论，只显示顶级评论（parent_id 为 NULL）
	var topLevelComments []models.Comment
	if err := config.DB.Where("article_id = ? AND parent_id IS NULL", id).
		Preload("User").
		Preload("Replies.User").
		Order("created_at DESC").Find(&topLevelComments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch comments"})
		return
	}

	// 递归预加载所有层级的回复
	for i := range topLevelComments {
		loadNestedReplies(&topLevelComments[i])
	}

	// 将过滤后的评论赋值给文章
	article.Comments = topLevelComments

	// 增加浏览次数
	config.DB.Model(&article).Update("view_count", article.ViewCount+1)

	c.JSON(http.StatusOK, gin.H{"article": article.ToResponse()})
}

func CreateArticle(c *gin.Context) {
	user, _ := c.Get("user")
	currentUser := user.(models.User)

	var req models.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	article := models.Article{
		Title:      req.Title,
		Content:    req.Content,
		Summary:    req.Summary,
		CoverImage: req.CoverImage,
		AuthorID:   currentUser.ID,
		CategoryID: req.CategoryID,
		Status:     req.Status,
	}

	if err := config.DB.Create(&article).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create article"})
		return
	}

	// 添加标签
	if len(req.TagIDs) > 0 {
		var tags []models.Tag
		config.DB.Find(&tags, req.TagIDs)
		config.DB.Model(&article).Association("Tags").Append(tags)
	}

	// 重新加载关联数据
	config.DB.Preload("Author").Preload("Category").Preload("Tags").First(&article, article.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Article created successfully",
		"article": article.ToResponse(),
	})
}

func UpdateArticle(c *gin.Context) {
	id := c.Param("id")
	user, _ := c.Get("user")
	currentUser := user.(models.User)

	var article models.Article
	if err := config.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	// 检查权限
	if article.AuthorID != currentUser.ID && currentUser.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}

	var req models.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Summary != "" {
		updates["summary"] = req.Summary
	}
	if req.CoverImage != "" {
		updates["cover_image"] = req.CoverImage
	}
	if req.CategoryID != nil {
		updates["category_id"] = req.CategoryID
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	if err := config.DB.Model(&article).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update article"})
		return
	}

	// 更新标签
	if len(req.TagIDs) > 0 {
		var tags []models.Tag
		config.DB.Find(&tags, req.TagIDs)
		config.DB.Model(&article).Association("Tags").Replace(tags)
	}

	// 重新加载关联数据
	config.DB.Preload("Author").Preload("Category").Preload("Tags").First(&article, article.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Article updated successfully",
		"article": article.ToResponse(),
	})
}

func DeleteArticle(c *gin.Context) {
	id := c.Param("id")
	user, _ := c.Get("user")
	currentUser := user.(models.User)

	var article models.Article
	if err := config.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	// 检查权限
	if article.AuthorID != currentUser.ID && currentUser.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}

	if err := config.DB.Delete(&article).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete article"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Article deleted successfully"})
}

func GetMyArticles(c *gin.Context) {
	user, _ := c.Get("user")
	currentUser := user.(models.User)

	var articles []models.Article
	query := config.DB.Preload("Category").Preload("Tags").Where("author_id = ?", currentUser.ID)

	// 分页
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// 状态过滤
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Model(&models.Article{}).Count(&total)

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&articles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch articles"})
		return
	}

	responses := make([]models.ArticleResponse, len(articles))
	for i, article := range articles {
		responses[i] = article.ToResponse()
	}

	c.JSON(http.StatusOK, gin.H{
		"articles": responses,
		"total":    total,
		"page":     page,
		"limit":    limit,
	})
}
