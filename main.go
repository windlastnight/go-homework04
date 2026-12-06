package main

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"

	"homework04/project/config"
	"homework04/project/handlers"
	"homework04/project/loggers"
	"homework04/project/middleware"
	"homework04/project/models"
	"homework04/project/services"
	"homework04/project/utils"
)

func main() {
	// 加载配置
	cfg, err := config.Load()

	// 加载日志配置
	loggers.InitLogrus()

	if err != nil {
		logrus.Fatalf("Error loading config: %v", err)
	}

	// 初始化数据库
	db, err := gorm.Open(sqlite.Open("blog_sqlite.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Silent for tests, use logger.Info for development
		// NamingStrategy: Customize how GORM names tables and columns
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",    // Prefix for all table names (e.g., "app_")
			SingularTable: false, // Use singular table names (User -> user instead of users)
			NoLowerCase:   false, // Disable automatic lowercasing
			NameReplacer:  nil,   // Custom name replacer function
		},
	})
	if err != nil {
		logrus.Fatalf("Failed to connect database: %v", err)
	}

	// 自动迁移
	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}); err != nil {
		logrus.Fatalf("Failed to migrate database: %v", err)
	}

	// 初始化服务
	userService := services.NewUserService(db)
	userHandler := handlers.NewUserHandler(userService, []byte(cfg.JWT.Secret))

	postService := services.NewPostService(db)
	commentService := services.NewCommentService(db, postService)

	postHandler := handlers.NewPostHandler(postService, commentService)
	commentHandler := handlers.NewCommentHandler(commentService)

	// 创建 Gin 引擎
	r := gin.Default()

	// 全局中间件
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		utils.Success(c, gin.H{
			"status": "ok",
		})
	})

	// 公开路由
	public := r.Group("/api/v1")
	{
		public.POST("/users/register", userHandler.Register)
		public.POST("/users/login", userHandler.Login)
		public.GET("/posts/list", postHandler.GetPostList)
		public.GET("/posts/:post_id", postHandler.GetPostDetail)
		public.GET("/comments/:post_id", commentHandler.GetCommentList)
	}

	// 需要认证的路由
	protected := r.Group("/api/v1")
	protected.Use(middleware.Auth([]byte(cfg.JWT.Secret)))
	{
		protected.POST("/posts/create", postHandler.CreatePost)
		protected.PUT("/posts", postHandler.UpdatePost)
		protected.DELETE("posts/:post_id", postHandler.DeletePost)
		protected.POST("/comments/create", commentHandler.CreateComment)

		protected.GET("/users/me", userHandler.GetProfile)
		protected.PUT("/users/me", userHandler.UpdateProfile)
	}

	// 启动服务器
	addr := cfg.Server.Host + ":" + cfg.Server.Port
	logrus.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		logrus.Fatalf("Failed to start server: %v", err)
	}
}
