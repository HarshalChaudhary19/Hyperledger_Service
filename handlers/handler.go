package handlers

import (
	"Hyperledger_Service/models"
	"Hyperledger_Service/response"
	"Hyperledger_Service/services"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type HandlerStruct struct {
	UserFabric services.IdentityServiceI
}

func NewHandlerInstance(userHandler services.IdentityServiceI) *HandlerStruct {
	return &HandlerStruct{UserFabric: userHandler}
}

func (handler *HandlerStruct) RegisterUser(c *gin.Context) {
	var userRec models.UserSent
	if err := c.ShouldBindJSON(&userRec); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	userDetails, err := handler.UserFabric.RegisterUser(ctx, userRec.EnrollId, userRec.EnrollSecret, userRec.Org)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	response.SuccessResponse(c, userDetails)
}

func (handler *HandlerStruct) RegisterAdmin(c *gin.Context) {
	var identitySent models.IdentitySent
	if err := c.ShouldBindJSON(&identitySent); err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	admin, err := handler.UserFabric.RegisterAdmin(ctx, identitySent.EnrollId, identitySent.EnrollSecret, identitySent.Org, identitySent.MspID, identitySent.Affiliation)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Error Registering Admin!")
		fmt.Println("Error is this", err.Error())
		return
	}
	fmt.Println("Hello")
	response.Response(c, http.StatusOK, admin)
}

func (handler *HandlerStruct) GetAdminIdentities(c *gin.Context) {
	listIdentities, err := handler.UserFabric.GetAllAdminIdentities()
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Error Registering Admin!")
		fmt.Println("Error is this", err.Error())
		return
	}
	response.Response(c, http.StatusOK, listIdentities)
}

func (handler *HandlerStruct) DeleteAdmins(c *gin.Context) {
	err := handler.UserFabric.DeleteAdmins()
	if err != nil {
		response.ErrorResponse(c, http.StatusInternalServerError, "Error Deleting Admin!")
		fmt.Println("Error is this", err.Error())
		return
	}
	response.Response(c, http.StatusNoContent, nil)
}
