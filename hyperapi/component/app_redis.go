package component

import (
	"fmt"
	"time"

	config "github.com/spf13/viper"
	"gopkg.in/redis.v5"
)

var redisClient map[string]*redis.Client = map[string]*redis.Client{}

func RedisClient(node string) *redis.Client {

	if val, ok := redisClient[node]; ok {
		return val
	}

	// get the key name for connection credentials from targeted instance
	used_host := config.GetString(fmt.Sprintf("redis.usage.%s.host", node))
	db := config.GetInt(fmt.Sprintf("redis.usage.%s.db", node))

	// get the real credentials from master connections
	host := config.GetString(fmt.Sprintf("redis.connections.%s.host", used_host))
	password := config.GetString(fmt.Sprintf("redis.connections.%s.password", used_host))
	maxRetries := config.GetInt(fmt.Sprintf("redis.connections.%s.max_retries", used_host))
	idleTimeout := time.Duration(config.GetInt(fmt.Sprintf("redis.connections.%s.idle_timeout", used_host)))

	client := redis.NewClient(&redis.Options{
		Addr:        host,
		Password:    password,
		DB:          db,
		MaxRetries:  maxRetries,
		IdleTimeout: time.Second * idleTimeout,
	})

	redisClient[node] = client

	return client
}

func CloseRedis() {
	for _, c := range redisClient {
		c.Close()
	}
}
