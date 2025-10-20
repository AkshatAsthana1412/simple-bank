package api

import (
	db "simple-bank/db/sqlc"

	"github.com/gin-gonic/gin"
)

type Server struct {
	store  *db.Store
	router *gin.Engine
}

// create new HTTP server and setup routing

func NewServer(s *db.Store) *Server {
	server := &Server{store: s}

	router := gin.Default()
	router.Use(corsMiddleware())

	// routes
	router.POST("/accounts", server.createAccount)
	router.GET("/accounts/:id", server.getAccount)
	router.GET("/accounts", server.listAccounts)
	router.POST("/transfers", server.createTransfer)
	server.router = router

	return server
}

func corsMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// origin := c.Request.Header.Get("Origin")
		ctx.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		ctx.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, PATCH, DELETE")
		ctx.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if ctx.Request.Method == "OPTIONS" {
			ctx.AbortWithStatus(204)
		}
		ctx.Next()
	}
}

func errResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}

func (s *Server) Start(addr string) error {
	if err := s.router.Run(addr); err != nil {
		return err
	}
	return nil
}
