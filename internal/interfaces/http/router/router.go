package router

import (
	"caramelo_core_api/internal/app"
	"caramelo_core_api/internal/application/service"
	"caramelo_core_api/internal/infra/database/mongo"
	"caramelo_core_api/internal/infra/repository"
	"caramelo_core_api/internal/interfaces/http/handler"
	"caramelo_core_api/internal/interfaces/http/middleware"
	"caramelo_core_api/internal/interfaces/http/response"
	"caramelo_core_api/internal/pkg/auth"
	"caramelo_core_api/pkg/logger"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// Setup configures the Gin engine and routes.
func Setup(cfg app.Config, db *mongo.MongoDatabase) *gin.Engine {
	// Set Gin mode
	gin.SetMode(cfg.HTTP.AppMode)

	r := gin.New()

	// Global Middlewares
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())

	// Dependencies
	userRepo := repository.NewUserRepository(db.GetDatabase())
	clientRepo := repository.NewClientRepository(db.GetDatabase())

	tokenService := auth.NewTokenService(cfg.Auth.JWTSecret, cfg.Auth.JWTIssuer, cfg.Auth.JWTAudience)

	userService := service.NewUserService(userRepo, tokenService)
	clientService := service.NewClientService(clientRepo)

	userHandler := handler.NewUserHandler(userService)
	clientHandler := handler.NewClientHandler(clientService)

	// Routes
	api := r.Group("/api/v1")
	{
		// Health Check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, response.Success("system healthy", gin.H{"status": "ok"}))
		})

		// Protected Routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(tokenService))
		protected.Use(middleware.RateLimit(rate.Limit(10), 20)) // Higher rate limit for authenticated users
		{
			// Users
			users := protected.Group("/users")
			{
				users.GET("/me", userHandler.Me)
			}

			// Clients
			clients := protected.Group("/clients")
			{
				clients.POST("", clientHandler.Create)
				clients.GET("", clientHandler.List)
				clients.GET("/:id", clientHandler.GetByID)
				clients.PUT("/:id", clientHandler.Update)
				clients.DELETE("/:id", clientHandler.Delete)
			}
		}

		// Public Routes (Users registration)
		users := api.Group("/users")
		{
			// Apply rate limit: 5 requests per second, burst 10
			users.Use(middleware.RateLimit(rate.Limit(5), 10))
			users.POST("", userHandler.Register)
			users.POST("/register", userHandler.Register) // Alias
		}
	}

	logger.Info("Router setup completed")
	return r
}
