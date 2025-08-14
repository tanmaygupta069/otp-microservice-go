package router

import (
	"github.com/gin-gonic/gin"
	"github.com/tanmaygupta069/otp-microservice-go/internal/controller"
)


func GetRouter() *gin.Engine{
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
        c.String(200, "Hello, HTTPS!")
    })
	router.POST("/generate",controller.GenerateOtpController)

	router.POST("/validate",controller.ValidateOtpController)

	router.POST("/resend",controller.ResendOtpController)
	return router
}