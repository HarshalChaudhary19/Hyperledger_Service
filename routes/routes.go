package routes

import (
	"Hyperledger_Service/handlers"
	"Hyperledger_Service/services"
	"fmt"
	"net/http"
	"os"
)

func (server *Server) Routes() http.Handler {
	g := server.Gin
	//Variables required to pass into the NewUserService
	fmt.Println("Env variable encry key", os.Getenv("FABRIC_ENCRYPTION_KEY"))
	encryptionKey := os.Getenv("FABRIC_ENCRYPTION_KEY")
	encKeyByte := []byte(encryptionKey)
	caUrl := "https://localhost:7054"
	caUrlorg2 := "https://localhost:8054" //New
	caTlsCertPath := `D:\Projects\Hyperledger Service\fabric\cert\bootstrap-admin\org1\ca-cert.pem`
	caTLSCertPathorg2 := `D:\Projects\Hyperledger Service\fabric\cert\bootstrap-admin\org2\ca-cert.pem` //New
	workDir := `D:\Projects\Hyperledger Service\newAdmin-certs`
	workDirorg2 := `D:\Projects\Hyperledger Service\newAdmin-certs-org2` //New
	//Initialize Service
	userService := services.NewUserService(encKeyByte, caUrl, caUrlorg2, caTLSCertPathorg2, workDirorg2, caTlsCertPath, workDir, server.DB)

	//Initializing Handlers
	userHandler := handlers.NewHandlerInstance(userService)
	v1Users := g.Group("/userfabric/v1")
	{
		v1Users.POST("/registerAdmin", userHandler.RegisterAdmin)
		v1Users.POST("/registerUser", userHandler.RegisterUser)
		v1Users.GET("/allIdentities", userHandler.GetAdminIdentities)
		v1Users.DELETE("/deleteallAdmins", userHandler.DeleteAdmins)
	}
	return g
}
