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
	// routes
	router.POST("/accounts", server.createAccount)
	router.GET("/accounts/:id", server.getAccount)
	router.GET("/accounts", server.listAccounts)

	server.router = router

	return server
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
