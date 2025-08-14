package controller

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/tanmaygupta069/otp-microservice-go/internal/service"
	"github.com/tanmaygupta069/otp-microservice-go/pkg/mailer"
	"github.com/tanmaygupta069/otp-microservice-go/pkg/redis"
)

type requestBodyGenerate struct{
	UserMail string `json:"mail" binding:"required,email"`
	Usecase string	`json:"usecase" binding:"required"`
	Expiry int		`json:"expiry_in_min"`

}
func GenerateOtpController(c *gin.Context) {
	var req requestBodyGenerate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	redisClient:=redis.NewRedisClient()
	
	service:=service.ReturnServiceImplementation(*redisClient)

	res,err:=service.IsOtpAvailable(req.UserMail)

	if(err!=nil){
		c.JSON(400,gin.H{
			"error":err.Error(),
		})
		return
	}
	if res>0{
		c.JSON(500,gin.H{
			"error":"otp already sent.",
		}) 
		return
	}

	otp:=service.GenerateOtp()
	
	if err:=service.SetOtp(req.UserMail,otp,req.Expiry);err!=nil{
		fmt.Println("error:",err.Error())
		c.JSON(400,gin.H{
			"error":err.Error(),
		})
		return
	}

	// mail package

	mailer:=mailer.NewMailer()
	if err:=mailer.SendOtp(req.UserMail,otp);err!=nil{
		fmt.Println("error in sending mail")
		c.JSON(400,gin.H{
			"error":err.Error(),
		})
		return
	}

	fmt.Printf("otp : %d",otp)
	c.JSON(200,gin.H{
		"message": fmt.Sprintf("Otp successfully generated and sent to %s",req.UserMail),
	})
}