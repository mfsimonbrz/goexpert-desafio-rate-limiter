package ratelimiter

import (
	"log"
	"net/http"
	"time"

	"github.com/mfsimonbrz/goexpert-desafio-rate-limiter/cache"
	"github.com/mfsimonbrz/goexpert-desafio-rate-limiter/utils"
)

type RateLimiter struct {
	cache               cache.CacheInterface
	blockTime           time.Duration
	requestsPerSecondIp int
}

func NewRateLimiter(cache cache.CacheInterface, blockTime time.Duration, requestsPerSecondIp int) *RateLimiter {
	return &RateLimiter{
		cache:               cache,
		requestsPerSecondIp: requestsPerSecondIp,
		blockTime:           blockTime,
	}
}

func (rl *RateLimiter) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("API_KEY")
		if apiKey != "" {
			keyLimit := rl.cache.GetApiKeyLimit(apiKey)
			requestAllowed, err := rl.cache.AddCacheItem(apiKey, keyLimit, rl.blockTime)
			if err != nil {
				log.Default().Println(err.Error())
				return
			}
			if !requestAllowed {
				w.WriteHeader(http.StatusTooManyRequests)
				utils.WriteMessage(w, "You have reached the maximum number of requests or actions allowed within a certain time frame!")
				return
			}
		} else {
			ipAddress := utils.GetClientIPAddr(r)
			requestAllowed, _ := rl.cache.AddCacheItem(ipAddress, rl.requestsPerSecondIp, rl.blockTime)
			if !requestAllowed {
				w.WriteHeader(http.StatusTooManyRequests)
				utils.WriteMessage(w, "You have reached the maximum number of requests or actions allowed within a certain time frame!")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) Close() {
	rl.cache.Close()
}

func (rl *RateLimiter) Clear() {
	rl.cache.Clear()
}

func (rl *RateLimiter) LoadApiKeyLimits(requestsPerSecondApiKey string) {
	rl.cache.LoadApiKeyLimits(requestsPerSecondApiKey)
}
