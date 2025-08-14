package controller

import (
	"fmt"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/tanmaygupta069/otp-microservice-go/internal/validators"
	"github.com/tanmaygupta069/otp-microservice-go/internal/service"
	"github.com/tanmaygupta069/otp-microservice-go/pkg/redis"
)

type requestBodyValidate struct{
	UserMail string `json:"userMail" binding:"required,email"`
	Usecase string	`json:"usecase"`
	Otp string		`json:"otp" binding:"required"`

}

func ValidateOtpController(c *gin.Context) {
	var req requestBodyValidate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if !validators.IsValidOtp(req.Otp){
		c.JSON(400, gin.H{"error": "the otp must be numeric"})
	}

	redisClient:=redis.NewRedisClient()
	
	service:=service.ReturnServiceImplementation(*redisClient)

	otp:=service.GetOtp(req.UserMail)
	if otp=="" {
        c.JSON(http.StatusForbidden, gin.H{
            "error": "OTP expired or does not exist",
        })
        return
    }
	if req.Otp!=otp{
		triesLeft,err:=service.DecrementTries(req.UserMail)
		if err!=nil{
			fmt.Println("Error in decrementing remaining tries:", err.Error())
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		
		if triesLeft <= 0 {
            _,err = service.DeleteOtp(req.UserMail)
            if err != nil {
                fmt.Println("Error in deleting OTP:", err.Error())
                c.JSON(500, gin.H{"error": err.Error()})
                return
            }
            c.JSON(400, gin.H{"error": "No remaining attempts. OTP expired."})
            return
        }

		c.JSON(http.StatusUnauthorized,gin.H{
			"warning":fmt.Sprintf("invalid otp you have %d tries remaining",triesLeft),
		})

		return

	}
	_,er:=service.DeleteOtp(req.UserMail)
		if er!=nil{
			fmt.Println("error in deleting otp")
			c.JSON(500,gin.H{
				"message":er.Error(),
			})
			return
		}
		
	c.JSON(200,gin.H{
		"message":"otp is valid",
	})

}

