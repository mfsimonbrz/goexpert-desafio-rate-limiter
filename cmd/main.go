package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/mfsimonbrz/goexpert-desafio-rate-limiter/cache"
	"github.com/mfsimonbrz/goexpert-desafio-rate-limiter/ratelimiter"
	"github.com/mfsimonbrz/goexpert-desafio-rate-limiter/utils"
)

var requestsPerSecondIp int
var requestsPerSecondApiKey string
var refreshIntervalInMinutes int
var blockTime time.Duration
var rateLimiter ratelimiter.RateLimiter

func init() {
	godotenv.Load(".env")
	var err error
	requestsPerSecondIp, err = strconv.Atoi(os.Getenv("IP_REQUESTS_PER_SECOND"))
	if err != nil {
		panic("IP_REQUESTS_PER_SECOND environment variable is not set or invalid.")
	}
	requestsPerSecondApiKey = os.Getenv("API_TOKEN_REQUESTS_PER_SECOND")
	if requestsPerSecondApiKey == "" {
		panic("API_TOKEN_REQUESTS_PER_SECOND environment variable is not set.")
	}
	refreshIntervalInMinutes, err = strconv.Atoi(os.Getenv("REFRESH_INTERVAL_IN_MINUTES"))
	if err != nil {
		panic("REFRESH_INTERVAL_IN_MINUTES environment variable is not set or invalid.")
	}
	blockTime = time.Duration(refreshIntervalInMinutes) * time.Minute
	redisHost := os.Getenv("REDIS_HOST")
	if redisHost == "" {
		panic("REDIS_HOST environment variable is not set.")
	}
	redisPort := os.Getenv("REDIS_PORT")
	if redisPort == "" {
		panic("REDIS_PORT environment variable is not set.")
	}
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDatabaseStr := os.Getenv("REDIS_DB")
	if redisDatabaseStr == "" {
		panic("REDIS_DB environment variable is not set.")
	}
	redisDatabase, err := strconv.Atoi(redisDatabaseStr)
	if err != nil {
		panic("REDIS_DB environment variable is invalid.")
	}
	if redisHost != "" {
		log.Default().Println("Redis configs found. Connecting to Redis...")
		cache := cache.NewRedisCache(redisHost, redisPort, redisPassword, redisDatabase)
		rateLimiter = *ratelimiter.NewRateLimiter(cache, blockTime, requestsPerSecondIp)
	} else {
		panic("No cache configuration found. Please check your environment variables.")
	}
	rateLimiter.Clear()
	rateLimiter.LoadApiKeyLimits(requestsPerSecondApiKey)
}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(rateLimiter.Handle)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		utils.WriteMessage(w, "oh, hello world!")
	})

	defer rateLimiter.Close()

	log.Default().Println("Server started. Listening in port 8080...")
	http.ListenAndServe(":8080", r)
}
