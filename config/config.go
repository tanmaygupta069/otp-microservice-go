package config

import (
	"github.com/joho/godotenv"
	"os"
	"log"
	"strconv"
)



func GetConfig() (*Config,error){
	err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found, using system environment variables")
    }

	config := &Config{
        Port: getEnv("PORT", "8080"),
		RedisConfig: RedisConfig{
			Port: getEnvInt("REDIS_PORT",6379),
			User: getEnv("REDIS_USER","tanmay"),
			Password: getEnv("REDIS_PASS",""),
			Dabatabase: getEnvInt("REDIS_DB",0),
			Host: getEnv("REDIS_HOST",""),
		},
		MySqlConfig: MySqlConfig{
			Port: getEnvInt("MYSQL_PORT",3306),
			User: getEnv("MYSQL_USER","root"),
			Password: getEnv("MYSQL_PASS",""),
			Dabatabase: getEnv("MYSQL_DB","gratitude"),
			Host: getEnv("MYSQL_HOST","localhost"),
		},
		MailerConfig:MailerConfig{
			SMTPServer:  getEnv("SMTP_SERVER",""),
			Port:        getEnv("MAILER_PORT","587"),
			SenderEmail: getEnv("MAILER_SENDER",""),
			SenderPass:  getEnv("MAILER_PASS",""),
		},
    }
	return config,nil
}

func getEnvInt(key string, defaultValue int) int {
    if value, exists := os.LookupEnv(key); exists {
        result,err:= strconv.Atoi(value)
		if err == nil {
			return result
		}
    }
    return defaultValue
}

func getEnv(key, defaultValue string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return defaultValue
}

