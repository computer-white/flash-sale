package dependence

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func NewMysql() *gorm.DB {
	dsn := os.Getenv("DSN")
	if dsn == "" {
		log.Fatal("DSN env is required")
	}
	for i := 0; i < 5; i++ {
		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			return db
		}
		log.Printf("mysql 连接失败, 准备重试 (%d/5)...", i+1)
		time.Sleep(2 * time.Second)
	}
	log.Fatal("mysql 连接彻底失败")
	return nil
}

func NewRedis() *redis.Client {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		log.Fatal("REDIS_ADDR env is required")
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	for i := 0; i < 5; i++ {
		if err := rdb.Ping(context.Background()).Err(); err == nil {
			return rdb
		}
		log.Printf("Redis 连接失败, 准备重试 (%d/5)...", i+1)
		time.Sleep(2 * time.Second)
	}
	log.Fatal("Redis 连接彻底失败")
	return nil
}
