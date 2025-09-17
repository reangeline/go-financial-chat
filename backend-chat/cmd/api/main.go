package main

import (
	"database/sql"
	"fmt"

	"strconv"

	_ "github.com/lib/pq"
	configs "github.com/reangeline/go-financial-chat/backend-chat/config"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http"
	"github.com/redis/go-redis/v9"
)

func main() {
	configs := configs.Load()

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		configs.DBHost, configs.DBPort, configs.DBUser, configs.DBPassword, configs.DBName,
	)

	dbIndex, err := strconv.Atoi(configs.RedisDB)
	if err != nil {
		panic(fmt.Sprintf("Invalid RedisDB value: %v", err))
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     configs.RedisAddr,
		Password: configs.RedisPassword,
		DB:       dbIndex,
	})

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		panic(err)
	}

	http.ServerHttp(db, rdb, configs)

}
