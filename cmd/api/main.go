package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	configs "github.com/reangeline/go-financial-chat/config"
	"github.com/reangeline/go-financial-chat/internal/transport/http"
)

func main() {
	configs := configs.Load()

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		configs.DBHost, configs.DBPort, configs.DBUser, configs.DBPassword, configs.DBName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		panic(err)
	}

	http.ServerHttp(db, configs)

}
