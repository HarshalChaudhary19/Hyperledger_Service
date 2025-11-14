package main

import (
	"Hyperledger_Service/config"
	"Hyperledger_Service/db"
	"Hyperledger_Service/routes"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	_ "github.com/joho/godotenv/autoload"
	"github.com/sirupsen/logrus"
	_ "modernc.org/sqlite"
)

func main() {
	//New Code for Starting Server
	newConfig := config.NewConfig()
	database := db.InitDB(newConfig.DB)
	httpsV := gin.Default()
	srv := &http.Server{
		Handler: httpsV,
	}
	//Creating and Storing Sessions
	store := cookie.NewStore([]byte("SecretKey-For-Auth"))
	store.Options(sessions.Options{
		MaxAge:   60 * 30, // 30 minutes (in seconds)
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // set true when using HTTPS
		SameSite: http.SameSiteLaxMode,
	})

	httpsV.Use(sessions.Sessions("NewSession", store))
	app := routes.NewServer(newConfig, httpsV, database)
	app.Routes()
	// Not MINE
	// Running the server on another Goroutine
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- app.Run(newConfig.HTTP.Port)
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logrus.Println("Server is shutting down...")
	// Create a context with a timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Attempt to gracefully shutdown the server
	if err := app.Shutdown(ctx, srv); err != nil {
		logrus.Printf("Failed to gracefully shutdown the server: %v\n", err)
	}
	// // Wait for the server to shutdown
	select {
	case err := <-serverErr:
		if err != nil {
			logrus.Printf("Server error: %v\n", err)
		}
	case <-ctx.Done():
		logrus.Println("Graceful shutdown timeout exceeded")
	}

	logrus.Println("Server stopped.")

	//Old Code for Starting Server

	// dsn := "host=localhost user=postgres password=Harshal@2003 dbname=eventsapp port=5432 sslmode=disable TimeZone=Asia/Kolkata"
	// // db, err := gorm.Open(sqlite.Open("./data.db"), &gorm.Config{})
	// db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	// if err != nil {
	// 	log.Fatal("Cannot Connect to DB", err)
	// }

	// err2 := db.AutoMigrate(
	// 	&models.Event{},
	// 	&models.User{},
	// 	&models.Attendees{},
	// )
	// if err2 != nil {
	// 	log.Fatal("Failed to migrate tables:", err2)
	// }
	// model := models.NewModels(db)

	// redisClient := config.NewRedisClient()
	// app := &models.Application{
	// 	Port:   env.GetENVIntegers("PORT", 8080),
	// 	Models: model,
	// 	Cache:  redisClient,
	// }
	// var tempRout *routes.RouteStruct

	// server := &http.Server{
	// 	Addr:         fmt.Sprintf(":%d", app.Port),
	// 	Handler:      tempRout.Routes(),
	// 	IdleTimeout:  time.Minute,
	// 	ReadTimeout:  10 * time.Second,
	// 	WriteTimeout: 30 * time.Second,
	// }

	// if err := server.ListenAndServe(); err != nil {
	// 	log.Fatal("Error for Server", err)
	// }

	// if err := app.Serve(); err != nil {
	// 	log.Fatal("Hello", err)
	// }
}
