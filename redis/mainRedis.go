package redis

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
)

var (
	ctx         = context.Background()
	redisClient *redis.Client
	cacheTTL    = 10 * time.Minute
)

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func InitRedis() {
	addr := getEnv("REDIS_ADDR", "localhost:6379")
	redisClient = redis.NewClient(&redis.Options{
		Addr: addr,
	})
	err := redisClient.Ping(ctx).Err()
	if err != nil {
		panic("Não conseguiu conectar no Redis: " + err.Error())
	}
	fmt.Println("✅ Conectado no Redis:", addr)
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
}

func CacheHandler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "Parametro 'url' é obrigatório", http.StatusBadRequest)
		return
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
