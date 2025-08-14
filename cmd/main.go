package main

import (
	"fmt"
	"github.com/tanmaygupta069/otp-microservice-go/config"
	"github.com/tanmaygupta069/otp-microservice-go/internal/router"
	"github.com/tanmaygupta069/otp-microservice-go/pkg/mysql"
	"github.com/tanmaygupta069/otp-microservice-go/pkg/redis"
)

func main(){
	cfg,err:= config.GetConfig()
	if(err!=nil){
		fmt.Println("an error occured ",err)
	}
	redis.InitializeRedisClient()
	mysql.InitializeSqlClient()
	router := router.GetRouter()
	router.Run(":"+cfg.Port)
}