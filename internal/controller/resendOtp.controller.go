package controller

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/tanmaygupta069/otp-microservice-go/internal/service"
	"github.com/tanmaygupta069/otp-microservice-go/pkg/mailer"
	"github.com/tanmaygupta069/otp-microservice-go/pkg/redis"
)

type requestBodyResend struct{
	UserMail string `json:"mail" binding:"required,email"`
	Usecase string	`json:"usecase" binding:"required"`
	Expiry int		`json:"expiry_in_min"`
}

func ResendOtpController(c *gin.Context) {
	var req requestBodyResend
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	redisClient:=redis.NewRedisClient()
	
	service:=service.ReturnServiceImplementation(*redisClient)

	res,err:=service.IsOtpAvailable(req.UserMail)
	if err!=nil { 
		fmt.Println("error in getting otp",err.Error())
		return
	}
	if res!=0{
		remainingTime:=service.GetRemaining(req.UserMail)
		if(remainingTime>0){
			c.JSON(400,gin.H{
				"message":fmt.Sprintf("otp already sent wait for %d seconds",remainingTime),
			})
			return
		}
		_,err:=service.DeleteOtp(req.UserMail)
		if err!=nil{
			fmt.Println("error in deleting otp",err.Error())
			c.JSON(500,gin.H{
				"error":err.Error(),
			})
			return
		}
	}
	otp:=service.GenerateOtp();
	if err := service.SetOtp(req.UserMail,otp,req.Expiry) ; err!=nil{
		fmt.Println("error in setting otp",err.Error())
		c.JSON(400,gin.H{
			"error":err.Error(),
		})
		return
	}
	
// mail package here

	mailer:=mailer.NewMailer()
	if err:=mailer.SendOtp(req.UserMail,otp);err!=nil{
		fmt.Println("error in sending mail")
		c.JSON(400,gin.H{
			"error":err.Error(),
		})
		return
	}

	c.JSON(200,gin.H{
		"message": fmt.Sprintf("Otp successfully generated and sent to %s",req.UserMail),
	})
}