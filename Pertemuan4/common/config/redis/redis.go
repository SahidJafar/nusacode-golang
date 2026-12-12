package redis

import (
	"context"
	"fmt"
	"time"

	"tugas4/common/handler/log"

	"github.com/redis/go-redis/v9"
)

type Redis struct{}

// ClientsRedis bernilai nil jika redis tidak diaktifkan di config.
var ClientsRedis *redis.Client

func (Redis) Connect(host, password string, db int) {
	log.Logrus("info", "🚀 starting load connection redis")

	client := redis.NewClient(&redis.Options{
		Addr:         host,
		Password:     password,
		DB:           db,
		DialTimeout:  time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		log.Logrus("error", fmt.Sprintf("   ❌ redis connection failed : %v", err))
		panic(fmt.Errorf("redis connection failed: %w", err))
	}

	ClientsRedis = client

	log.Logrus("info", "✅ finish load connection redis")
}

func (Redis) Close() {
	if ClientsRedis == nil {
		return
	}

	log.Logrus("info", "🚀 close redis connection")

	if err := ClientsRedis.Close(); err != nil {
		log.Logrus("error", fmt.Sprintf("   ❌ failed close redis : %v", err))
		return
	}

	log.Logrus("info", "✅ finish close redis connection")
}
