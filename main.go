package main

import (
	"fmt"

	"log"
	"net/http"
	"os"
	"time"

	"orquestrax/auth"
	"orquestrax/core"
	"orquestrax/loki"
	"orquestrax/redis"

	"github.com/joho/godotenv"
)

// Middleware para validar JWT
func JwtMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
			return
		}

		var token string
		fmt.Sscanf(authHeader, "Bearer %s", &token)

		secretKey := []byte(os.Getenv("JWT_SECRET"))
		if len(secretKey) == 0 {
			log.Fatal("JWT_SECRET não definido")
		}
		claims, err := auth.ValidarToken(token, secretKey)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		limiterMiddleware := redis.RedisRateLimitMiddleware(2, 10*time.Second, token)

		fmt.Println("✅ Token válido para usuário:", claims.Username)

		limiterMiddleware(next).ServeHTTP(w, r)
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Nenhum arquivo .env encontrado, usando variáveis do sistema")
	}
	core.Banner()

	fmt.Println("🤖 Iniciando Redis")
	if err := redis.InitRedis(); err != nil {
		log.Fatalf("Falha ao inicializar Redis: %v\nVerifique se o Redis está rodando em REDIS_ADDR (padrão localhost:6379)", err)
	}

	// chave secreta
	secretKey := []byte(os.Getenv("JWT_SECRET"))
	if len(secretKey) == 0 {
		log.Fatal("JWT_SECRET não definido")
	}

	// gerar token
	token, err := auth.GerarToken("orquestrax", "1", secretKey)
	if err != nil {
		log.Fatalf("Erro ao gerar token: %v", err)
	}
	fmt.Println("✅ Token Teste gerado:", token)

	http.HandleFunc("/api/get", JwtMiddleware(redis.CacheHandler))        // Rota protegida com JWT e Cacheamento
	loki.SendToLoki("info", redis.Info, "orquestrax", redis.UrlGlobal, 0) // Envia log para Loki

	http.HandleFunc("/api/cache", redis.CacheHandler) // Rota sem autenticação para testes

	fmt.Println("Servidor rodando na porta 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
