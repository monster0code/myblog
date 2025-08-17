package main

import (
	"log"
	"os"

	"myblog/config"
	"myblog/controllers"
	"myblog/middleware"
	"myblog/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

// 初始化默认数据
func initializeDefaultData() {
	// 检查是否已有分类数据
	var categoryCount int64
	config.DB.Model(&models.Category{}).Count(&categoryCount)
	if categoryCount == 0 {
		// 插入默认分类
		categories := []models.Category{
			{Name: "技术", Description: "技术相关的文章"},
			{Name: "生活", Description: "生活感悟和随笔"},
			{Name: "教程", Description: "学习教程和指南"},
		}
		config.DB.Create(&categories)
		log.Println("Default categories created")
	}

	// 检查是否已有标签数据
	var tagCount int64
	config.DB.Model(&models.Tag{}).Count(&tagCount)
	if tagCount == 0 {
		// 插入默认标签
		tags := []models.Tag{
			{Name: "Go", Color: "#00ADD8"},
			{Name: "Vue", Color: "#4FC08D"},
			{Name: "MySQL", Color: "#4479A1"},
			{Name: "Gin", Color: "#00ACD7"},
			{Name: "前端", Color: "#61DAFB"},
			{Name: "后端", Color: "#FF6B6B"},
			{Name: "数据库", Color: "#4ECDC4"},
			{Name: "教程", Color: "#45B7D1"},
		}
		config.DB.Create(&tags)
		log.Println("Default tags created")
	}

	// 检查是否已有管理员用户
	var adminCount int64
	config.DB.Model(&models.User{}).Where("role = ?", "admin").Count(&adminCount)
	if adminCount == 0 {
		// 创建默认管理员用户 (密码: admin123)
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin := models.User{
			Username:     "admin",
			Email:        "admin@myblog.com",
			PasswordHash: string(hashedPassword),
			Role:         "admin",
			Nickname:     "Echo",
			Signature:    "天行健,君子以自强不息",
			Description:  "重度精神内耗患者",
			Avatar:       "/images/avatar.jpg",
			GitHub:       "https://github.com/echo",
			RSS:          "/rss",
			Music:        "https://music.163.com",
			Bilibili:     "https://space.bilibili.com/echo",
		}
		config.DB.Create(&admin)
		log.Println("Default admin user created")
	}
}

func main() {
	// 加载环境变量
	if err := godotenv.Load("config.env"); err != nil {
		log.Println("Warning: config.env file not found")
	}

	// 初始化数据库
	config.InitDB()

	// 自动迁移数据库表
	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Tag{},
		&models.Article{},
		&models.Comment{},
		&models.Like{},
	)

	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// 初始化默认数据
	initializeDefaultData()

	// 创建Gin实例
	r := gin.Default()

	// 配置CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 静态文件服务
	r.Static("/uploads", "./uploads")

	// API路由组
	api := r.Group("/api")
	{
		// 认证路由
		auth := api.Group("/auth")
		{
			auth.POST("/register", controllers.Register)
			auth.POST("/login", controllers.Login)
			auth.GET("/profile", middleware.AuthMiddleware(), controllers.GetProfile)
		}

		// 用户路由
		users := api.Group("/users")
		{
			users.POST("/register", controllers.Register)
			users.POST("/login", controllers.Login)
			users.GET("/profile", middleware.AuthMiddleware(), controllers.GetProfile)
			users.PUT("/profile", middleware.AuthMiddleware(), controllers.UpdateProfile)
			users.POST("/upload-avatar", middleware.AuthMiddleware(), controllers.UploadAvatar)
		}

		// 文章路由
		articles := api.Group("/articles")
		{
			articles.GET("", controllers.GetArticles)
			articles.GET("/my", middleware.AuthMiddleware(), controllers.GetMyArticles)
			articles.GET("/:id", controllers.GetArticle)
			articles.POST("", middleware.AuthMiddleware(), controllers.CreateArticle)
			articles.PUT("/:id", middleware.AuthMiddleware(), controllers.UpdateArticle)
			articles.DELETE("/:id", middleware.AuthMiddleware(), controllers.DeleteArticle)
		}

		// 分类路由
		categories := api.Group("/categories")
		{
			categories.GET("", controllers.GetCategories)
		}

		// 标签路由
		tags := api.Group("/tags")
		{
			tags.GET("", controllers.GetTags)
		}

		// 评论路由
		comments := api.Group("/comments")
		{
			comments.POST("", middleware.AuthMiddleware(), controllers.CreateComment)
			comments.GET("/article/:articleId", controllers.GetComments)
			comments.DELETE("/:id", middleware.AuthMiddleware(), controllers.DeleteComment)
		}

		// 点赞路由
		likes := api.Group("/likes")
		{
			likes.POST("", middleware.AuthMiddleware(), controllers.LikeArticle)
			likes.DELETE("/:articleId", middleware.AuthMiddleware(), controllers.UnlikeArticle)
			likes.GET("/status/:articleId", middleware.OptionalAuthMiddleware(), controllers.GetLikeStatus)
			likes.GET("/article/:articleId", controllers.GetArticleLikes)
		}

		// 统计数据路由
		stats := api.Group("/stats")
		{
			stats.GET("/site", controllers.GetSiteStats)
			stats.GET("/user", middleware.AuthMiddleware(), controllers.GetUserStats)
			stats.GET("/admin", middleware.AuthMiddleware(), controllers.GetUserProfile)
		}
	}

	// 启动服务器
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
