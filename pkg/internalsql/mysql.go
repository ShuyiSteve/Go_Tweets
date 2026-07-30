package internalsql

import (
	"database/sql"
	"fmt"
	"go_tweets/internal/config"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectMySQL(cfg *config.Config) (*sql.DB, error) {
	dataSouceName := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc%s", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
		"Asia%2FShanghai")
	db, err := sql.Open("mysql", dataSouceName)
	if err != nil {
		panic(err)
	}
	log.Println("database connected")
	return db, nil
}
