package redis

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"

	"orquestrax/loki"

	"github.com/go-redis/redis/v8"
)

var (
	ctx         = context.Background()
	redisClient *redis.Client
	cacheTTL    = 10 * time.Minute
	UrlGlobal   string
	Info        string
	ip          string
)

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func InitRedis() error {
	addr := getEnv("REDIS_ADDR", "localhost:6378")
	redisClient = redis.NewClient(&redis.Options{
		Addr: addr,
	})

	var err error
	// Tentar 3 vezes com backoff simples
	for i := 1; i <= 3; i++ {
		err = redisClient.Ping(ctx).Err()
		if err == nil {
			fmt.Println("\u2705 Conectado no Redis:", addr)
			return nil
		}
		fmt.Printf("Erro ao conectar no Redis (tentativa %d/3): %v\n", i, err)
		time.Sleep(time.Duration(i) * time.Second)
	}

	return fmt.Errorf("Não conseguiu conectar no Redis: %w", err)
}

func getAPIData(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return ioutil.ReadAll(resp.Body)
}

func updateCacheIfChanged(url string) {
	data, err := getAPIData(url)
	UrlGlobal = url
	if err != nil {
		fmt.Println("❌ Erro ao atualizar cache:", err)
		return
	}

	newHash := fmt.Sprintf("%x", sha256.Sum256(data))
	cacheKey := fmt.Sprintf("cache:data:%s", url)
	hashKey := fmt.Sprintf("cache:hash:%s", url)

	oldHash, _ := redisClient.Get(ctx, hashKey).Result()

	if oldHash == newHash {
		fmt.Println("✅ Cache ainda válido:", url)
		return
	}

	fmt.Println("♻️ Atualizando cache:", url)
	redisClient.Set(ctx, cacheKey, data, cacheTTL)
	redisClient.Set(ctx, hashKey, newHash, cacheTTL)

	loki.SendToLoki("info", Info, "orquestrax", UrlGlobal, 0)

}

func CacheHandler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "Parametro 'url' é obrigatório", http.StatusBadRequest)
		return
	}

	UrlGlobal = url

	info := map[string]string{
		"method":    r.Method,
		"path":      r.URL.Path,
		"query":     r.URL.RawQuery,
		"userAgent": r.UserAgent(),
	}
	jsonData, err := json.Marshal(info)

	if err != nil {
		fmt.Println("Erro ao gerar JSON:", err)
	} else {
		Info = string(jsonData)

		loki.SendToLoki("info", Info, "orquestrax", UrlGlobal, 0)
	}

	cacheKey := fmt.Sprintf("cache:data:%s", url)
	cachedData, err := redisClient.Get(ctx, cacheKey).Bytes()

	if err == redis.Nil {
		// Sem cache → busca agora e salva
		fmt.Println("🆕 Criando novo cache para:", url)
		data, err := getAPIData(url)
		if err != nil {
			http.Error(w, "Erro ao buscar API: "+err.Error(), 500)
			return
		}

		hash := fmt.Sprintf("%x", sha256.Sum256(data))
		redisClient.Set(ctx, cacheKey, data, cacheTTL)
		redisClient.Set(ctx, fmt.Sprintf("cache:hash:%s", url), hash, cacheTTL)

		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
		return
	}

	// Já existe cache → retorna de imediato
	fmt.Println("✅ Retornando cache:", url)
	w.Header().Set("Content-Type", "application/json")
	w.Write(cachedData)

	// Atualiza em background
	go updateCacheIfChanged(url)
}

func RedisRateLimitMiddleware(limit int, window time.Duration, key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := key

			count, err := redisClient.Incr(ctx, key).Result()
			if err != nil {
				http.Error(w, "Redis error", http.StatusInternalServerError)
				return
			}

			if count == 1 {
				redisClient.Expire(ctx, key, window)
			}

			if count > int64(limit) {
				fmt.Println("🚨 Too Many Requests for Token: ", key)

				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
