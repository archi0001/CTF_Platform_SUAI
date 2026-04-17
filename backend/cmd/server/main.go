package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/archi0001/CTF_Platform_New_Front/internal/config"
	"github.com/archi0001/CTF_Platform_New_Front/internal/database"
	"github.com/archi0001/CTF_Platform_New_Front/internal/handler"
	"github.com/archi0001/CTF_Platform_New_Front/internal/middleware"
	"github.com/archi0001/CTF_Platform_New_Front/internal/repository"
	"github.com/archi0001/CTF_Platform_New_Front/internal/service"
)

func main() {
	cfg := config.LoadConfig()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}
	log.Printf("Starting server in %s mode", cfg.Environment)
	log.Printf("Server will listen on port %s", cfg.ServerPort)
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()
	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	userRepo := repository.NewUserRepository(database.GetDB())
	eventRepo := repository.NewEventRepository(database.GetDB())
	newsRepo := repository.NewNewsRepository(database.GetDB())
	teamRepo := repository.NewTeamRepository(database.GetDB())

	authService := service.NewAuthService(userRepo, cfg)
	userService := service.NewUserService(userRepo)
	eventService := service.NewEventService(eventRepo)
	newsService := service.NewNewsService(newsRepo)
	teamService := service.NewTeamService(teamRepo, userRepo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	eventHandler := handler.NewEventHandler(eventService, userService)
	newsHandler := handler.NewNewsHandler(newsService)
	teamHandler := handler.NewTeamHandler(teamService)

	router := setupRouter(cfg, userService, authHandler, userHandler, eventHandler, newsHandler, teamHandler, authService)
	srv := &http.Server{Addr: ":" + cfg.ServerPort, Handler: router, ReadTimeout: cfg.ServerReadTimeout, WriteTimeout: cfg.ServerWriteTimeout, IdleTimeout: cfg.ServerIdleTimeout}
	go func() {
		log.Printf("Server starting on port %s in %s mode", cfg.ServerPort, cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}

func setupRouter(cfg *config.Config, userService *service.UserService, authHandler *handler.AuthHandler, userHandler *handler.UserHandler, eventHandler *handler.EventHandler, newsHandler *handler.NewsHandler, teamHandler *handler.TeamHandler, authService *service.AuthService) *gin.Engine {
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(middleware.LoggerMiddleware())

	// CORS Middleware
	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		}
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	publicGroup := router.Group("/api")
	{
		publicGroup.GET("/events", eventHandler.GetEvents)
		publicGroup.GET("/news", newsHandler.GetNews)
		publicGroup.GET("/team", teamHandler.GetTeam)
		publicGroup.GET("/user", userHandler.GetUserByID)
		publicGroup.POST("/user/login", authHandler.Login)
		publicGroup.POST("/user/new", authHandler.Register)
	}
	privateGroup := router.Group("/api")
	privateGroup.Use(middleware.AuthMiddleware(*authService))
	{
		privateGroup.GET("/profile", userHandler.GetProfile)
		privateGroup.PUT("/profile", userHandler.UpdateProfile)
		privateGroup.POST("/logout", authHandler.Logout)
		privateGroup.GET("/events/:id/credentials", eventHandler.GetMyCredentials)
	}
	adminGroup := router.Group("/api/admin")
	adminGroup.Use(middleware.AuthMiddleware(*authService))
	adminGroup.Use(middleware.AdminMiddleware(userService))
	{
		adminGroup.POST("/news", newsHandler.CreateNews)
		adminGroup.DELETE("/news/:id", newsHandler.DeleteNews)
		adminGroup.POST("/events", eventHandler.CreateEvent)
		adminGroup.PUT("/events/:id", eventHandler.UpdateEvent)
		adminGroup.DELETE("/events/:id", eventHandler.DeleteEvent)
		adminGroup.POST("/credentials", eventHandler.CreateCredential)
	}
	if cfg.IsDevelopment() {
		log.Println("Running in development mode with debug endpoints")
	}
	return router
}
