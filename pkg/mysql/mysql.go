package mysql

import (
	"database/sql"
	"fmt"
	"sync"

	_ "github.com/go-sql-driver/mysql"
	"github.com/tanmaygupta069/otp-microservice-go/config"
)

var mySqlClient *sql.DB

var once sync.Once

type SqlInterface interface {
	GetOne(key string) (string, error)
	GetAll(key string) (string, error)
	Insert(key string) (string, error)
	Delete(key string) (string, error)
	Exists(key string) (string, error)
}

type SqlServiceImplementation struct {
}

func NewSqlClient() *SqlServiceImplementation {
	return &SqlServiceImplementation{}
}

func InitializeSqlClient() {
	once.Do(func() {
		cfg, er := config.GetConfig()
		if er != nil {
			fmt.Println("error occured in sql client init")
		}
		dbConfig := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", cfg.MySqlConfig.User, cfg.MySqlConfig.Password, cfg.MySqlConfig.Host, cfg.MySqlConfig.Port, cfg.MySqlConfig.Dabatabase)
		db, err := sql.Open("mysql", dbConfig)
		if err != nil {
			fmt.Println("error occured while connecting to mysql")
		}
		errr := db.Ping()
		if errr != nil {
			fmt.Println("sql connection unsuccessful")
			return
		}
		fmt.Println("sql connection successful")
		mySqlClient = db
	})
}

func GetSqlClient() *sql.DB{
	if mySqlClient== nil {
		InitializeSqlClient()
	}
	return mySqlClient
}
