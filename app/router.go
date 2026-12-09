package app

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework04/project/handlers"
	"homework04/project/middleware"
	"homework04/project/services"
	"homework04/project/utils"
)

func NewRouter(db *gorm.DB, jwtSecret []byte) *gin.Engine {
	userService := services.NewUserService(db)
	userHandler := handlers.NewUserHandler(userService, jwtSecret)

	postService := services.NewPostService(db)
	commentService := services.NewCommentService(db, postService)
	postHandler := handlers.NewPostHandler(postService, commentService)
	commentHandler := handlers.NewCommentHandler(commentService)

	router := gin.Default()
	router.Use(middleware.CORS())

	router.GET("/health", func(c *gin.Context) {
		utils.Success(c, gin.H{"status": "ok"})
	})

	public := router.Group("/api/v1")
	{
		public.POST("/users/register", userHandler.Register)
		public.POST("/users/login", userHandler.Login)
		public.GET("/posts/list", postHandler.GetPostList)
		public.GET("/posts/:post_id", postHandler.GetPostDetail)
		public.GET("/comments/:post_id", commentHandler.GetCommentList)
	}

	protected := router.Group("/api/v1")
	protected.Use(middleware.Auth(jwtSecret))
	{
		protected.POST("/posts/create", postHandler.CreatePost)
		protected.PUT("/posts", postHandler.UpdatePost)
		protected.DELETE("/posts/:post_id", postHandler.DeletePost)
		protected.POST("/comments/create", commentHandler.CreateComment)
		protected.GET("/users/me", userHandler.GetProfile)
		protected.PUT("/users/me", userHandler.UpdateProfile)
	}

	return router
}
