package router

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/jartiststore/backend/internal/config"
	"github.com/jartiststore/backend/internal/handler"
	"github.com/jartiststore/backend/internal/middleware"
	"github.com/jartiststore/backend/internal/repository/postgres"
	"github.com/jartiststore/backend/internal/service"
)

// Server holds the router and dependencies
type Server struct {
	Engine        *gin.Engine
	Config        *config.Config
	HealthHandler *handler.HealthHandler
	ArtistHandler *handler.ArtistHandler
	AuthHandler   *handler.AuthHandler
}

// New creates a new server with all routes configured
func New(cfg *config.Config, db *sql.DB) *Server {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS(getCORSOrigins(cfg)))

	// Create repositories
	artistRepo := postgres.NewArtistRepository(db)

	// Create services
	authService := service.NewAuthService(artistRepo, middleware.NewAuth(cfg.JWTSecret))
	artistService := service.NewArtistService(artistRepo)

	// Create handlers
	healthHandler := handler.NewHealthHandler()
	authHandler := handler.NewAuthHandler(authService)
	artistHandler := handler.NewArtistHandler(artistService)

	// Create server
	return &Server{
		Engine:        router,
		Config:        cfg,
		HealthHandler: healthHandler,
		ArtistHandler: artistHandler,
		AuthHandler:   authHandler,
	}
}

// getCORSOrigins returns allowed origins based on environment
func getCORSOrigins(cfg *config.Config) []string {
	if cfg.IsProduction() {
		return []string{"https://jartiststore.com", "https://www.jartiststore.com"}
	}
	return []string{"*"}
}

// SetupRoutes configures all API routes
func (s *Server) SetupRoutes() {
	// Health endpoints
	s.Engine.GET("/health", s.HealthHandler.Health)
	s.Engine.GET("/ready", s.HealthHandler.Ready)

	// API v1 routes
	v1 := s.Engine.Group("/api/v1")
	{
		s.setupPublicRoutes(v1)
		s.setupAuthRoutes(v1)
		s.setupArtistRoutes(v1)
		s.setupAdminRoutes(v1)
	}
}

// setupPublicRoutes handles public storefront endpoints
func (s *Server) setupPublicRoutes(v1 *gin.RouterGroup) {
	// Artist storefront (public)
	v1.GET("/store/artists/:slug", s.ArtistHandler.GetPublicProfile)
	v1.GET("/store/artists", s.ArtistHandler.ListArtists)

	// Categories (public)
	v1.GET("/categories", s.notImplementedHandler())
	v1.GET("/categories/:slug/products", s.notImplementedHandler())

	// Genres (public)
	v1.GET("/genres", s.notImplementedHandler())
	v1.GET("/genres/:slug", s.notImplementedHandler())
	v1.GET("/genres/:slug/artists", s.notImplementedHandler())

	// Products (public)
	v1.GET("/products/:id", s.notImplementedHandler())

	// Checkout (public - Stripe webhook)
	checkout := v1.Group("/checkout")
	checkout.POST("/webhook", s.notImplementedHandler())
}

// setupAuthRoutes handles authentication endpoints
func (s *Server) setupAuthRoutes(v1 *gin.RouterGroup) {
	auth := v1.Group("/auth")
	{
		auth.POST("/register", s.AuthHandler.Register)
		auth.POST("/login", s.AuthHandler.Login)
		auth.POST("/refresh", s.AuthHandler.Refresh)
	}
}

// setupArtistRoutes handles artist-specific endpoints (authenticated)
func (s *Server) setupArtistRoutes(v1 *gin.RouterGroup) {
	auth := middleware.NewAuth(s.Config.JWTSecret)

	// Artist portal (requires auth)
	artist := v1.Group("/artists/me")
	artist.Use(auth.RequireAuth())
	{
		artist.GET("", s.ArtistHandler.GetProfile)
		artist.PUT("", s.ArtistHandler.UpdateProfile)
		artist.GET("/products", s.notImplementedHandler())
		artist.POST("/products", s.notImplementedHandler())
		artist.GET("/royalties", s.notImplementedHandler())
		artist.GET("/payouts", s.notImplementedHandler())
	}

	// Orders (requires auth)
	orders := v1.Group("/orders")
	orders.Use(auth.RequireAuth())
	{
		orders.GET("", s.notImplementedHandler())
		orders.GET("/:id", s.notImplementedHandler())
	}

	// Cart (requires auth)
	cart := v1.Group("/cart")
	cart.Use(auth.RequireAuth())
	{
		cart.GET("", s.notImplementedHandler())
		cart.POST("/items", s.notImplementedHandler())
		cart.PUT("/items/:id", s.notImplementedHandler())
		cart.DELETE("/items/:id", s.notImplementedHandler())
	}
}

// setupAdminRoutes handles admin endpoints
func (s *Server) setupAdminRoutes(v1 *gin.RouterGroup) {
	auth := middleware.NewAuth(s.Config.JWTSecret)

	admin := v1.Group("/admin")
	admin.Use(auth.RequireAuth())
	admin.Use(auth.RequireAdmin())
	{
		admin.GET("/artists", s.notImplementedHandler())
		admin.GET("/orders", s.notImplementedHandler())
		admin.PUT("/orders/:id/status", s.notImplementedHandler())
	}
}

// notImplementedHandler returns a 501 handler
func (s *Server) notImplementedHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(501, gin.H{"error": "not implemented yet"})
	}
}