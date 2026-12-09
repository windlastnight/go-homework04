package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"

	"homework04/project/app"
	"homework04/project/config"
	"homework04/project/loggers"
	"homework04/project/models"
)

func main() {
	// 加载配置
	cfg, err := config.Load()

	// 加载日志配置
	loggers.InitLogrus()

	if err != nil {
		logrus.Fatalf("Error loading config: %v", err)
	}

	gin.SetMode(cfg.Server.Mode)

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

	r := app.NewRouter(db, []byte(cfg.JWT.Secret))

	if cfg.JWT.Secret == "" || cfg.JWT.Secret == "your-secret-key-change-in-production" {
		logrus.Fatal("JWT secret 未配置，拒绝启动")
	}

	// 启动服务器
	addr := cfg.Server.Host + ":" + cfg.Server.Port
	logrus.Printf("Server starting on %s", addr)
	// if err := r.Run(addr); err != nil {
	// 	logrus.Fatalf("Failed to start server: %v", err)
	// }

	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logrus.Errorf("forced shutdown: %v", err)
	}
}
