package cache

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis"
)

type CacheInterface interface {
	AddCacheItem(apiKey string, limit int, blockDuration time.Duration) (bool, error)
	Clear()
	Close() error
	GetApiKeyLimit(apiKey string) int
	LoadApiKeyLimits(requestsPerSecondApiKey string)
}

type RedisCache struct {
	client *redis.Client
}

/* Redis Cache */

func NewRedisCache(redisHost, redisPort, redisPassword string, redisDBNo int) *RedisCache {
	return &RedisCache{
		client: redis.NewClient(&redis.Options{
			Addr:     fmt.Sprintf("%s:%s", redisHost, redisPort),
			Password: redisPassword,
			DB:       redisDBNo,
		}),
	}
}

func (rc *RedisCache) AddCacheItem(apiKey string, limit int, blockDuration time.Duration) (bool, error) {
	key := fmt.Sprintf("key-%s", apiKey)
	blockKey := "blocked:" + apiKey

	// verifica bloqueio
	if n, _ := rc.client.Exists(blockKey).Result(); n == 1 {
		return false, nil
	}

	count, err := rc.client.Incr(key).Result()
	if err != nil {
		return false, err
	}

	if count == 1 {
		rc.client.Expire(key, 2*time.Second)
	}

	if count > int64(limit) {
		rc.client.Set(blockKey, 1, blockDuration)
		return false, nil
	}

	return count <= int64(limit), nil
}

func (rc *RedisCache) Clear() {
	rc.client.FlushAll()
}

func (rc *RedisCache) Close() error {
	return rc.client.Close()
}

func (rc *RedisCache) LoadApiKeyLimits(requestsPerSecondApiKey string) {
	apiKeys := strings.SplitSeq(requestsPerSecondApiKey, ",")
	for apiKey := range apiKeys {
		key := strings.Split(apiKey, ":")[0]
		value := strings.Split(apiKey, ":")[1]
		rc.client.Append(key, value)
	}
}

func (rc *RedisCache) GetApiKeyLimit(apiKey string) int {
	result, err := rc.client.Get(apiKey).Result()
	if err != nil {
		return 0
	}

	limit, err := strconv.Atoi(result)
	if err != nil {
		return 0
	}

	return limit
}
