package routes

import (
	"Hyperledger_Service/config"
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	Cfg config.Config
	Gin *gin.Engine
	DB  *gorm.DB
}

func NewServer(cfg config.Config, httpHandle *gin.Engine, db *gorm.DB) *Server {

	return &Server{
		Cfg: cfg,
		Gin: httpHandle,
		DB:  db,
	}
}

func (server Server) Run(addr string) error {
	return server.Gin.Run(":" + addr)
}

func (s Server) Shutdown(ctx context.Context, srv *http.Server) error {

	// Gracefully shutdown the session of gin
	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("error closing session of gin: %v", err)
	}

	// Gracefully close the Kafka client
	// if err := s.KafkaClient.Close(); err != nil {
	// 	return fmt.Errorf("error closing Kafka client: %v", err)
	// }

	db, err := s.DB.DB()
	if err != nil {
		return err
	}

	// Attempt to gracefully close the database connection
	if err := db.Close(); err != nil {
		return err
	}

	return nil
}
