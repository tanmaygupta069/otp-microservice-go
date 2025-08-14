package service

import(
	"github.com/tanmaygupta069/otp-microservice-go/pkg/redis"
	"fmt"
	"math/rand"
    "time"
	"strconv"
)


type ServiceInterface interface{
	IsOtpAvailable(key string) (int64,error)
	SetOtp(key string,otp int,expiry int)(error)
	GenerateOtp()(int)
	GetOtp(key string)(string)
	GetRemaining(key string)(int64)
	GetTries(key string)(int)
	DecrementTries(key string)(int,error)
	DeleteOtp(key string)(int64,error)
}

type ServiceImplementation struct{
	redisClient redis.RedisServiceImplementation
}

func ReturnServiceImplementation(redisClient redis.RedisServiceImplementation)ServiceInterface{
	return &ServiceImplementation{
		redisClient: redisClient,
	}
}

func (s *ServiceImplementation) IsOtpAvailable(key string)(int64,error){
	res,err:=s.redisClient.Exists(key)
	if err!=nil { 
		fmt.Println("error in getting otp")
		return 0,err
	}
	return res,nil
}

func (s *ServiceImplementation) GenerateOtp()(int){
	source := rand.NewSource(time.Now().UnixNano())
    rng := rand.New(source)
    return rng.Intn(900000) + 100000
}

func (s *ServiceImplementation) SetOtp(key string,otp int,expiry int)(error){
	values:=map[string]interface{}{
		"otp": strconv.Itoa(otp),
		"timestamp": time.Now().Unix(),
		"remainingTries" : 3,
	}
	er:=s.redisClient.Set(key,values,expiry)
	return er
}

func (s *ServiceImplementation) GetOtp(key string)(string){
	response:=s.redisClient.Get(key)
	return response["otp"]
}

func (s *ServiceImplementation) GetRemaining(key string)(int64){
	response:=s.redisClient.Get(key)
	lastGen,_ :=strconv.ParseInt(response["timestamp"],10,64)
	remainingTime:=30-(time.Now().Unix()-lastGen)
	return remainingTime
}

func (s *ServiceImplementation) GetTries(key string)(int){
	response:=s.redisClient.Get(key)
	val,_:=strconv.Atoi(response["remainingTries"])
	return val
}

func (s *ServiceImplementation) DecrementTries(key string)(int,error){
	remainingTries,err:=s.redisClient.Decrement(key,"remainingTries")
	return int(remainingTries),err
}

func(s *ServiceImplementation) DeleteOtp(key string)(int64,error){
	val,err:=s.redisClient.Delete(key)
	if err!=nil{
		fmt.Println("error in deleting otp")
		return 0,err
	}
	return val,nil
}