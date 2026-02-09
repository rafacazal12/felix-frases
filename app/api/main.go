package main

import (
	"log"
	"net/http"
	"os"

	"felix-frases-api/internal/adapters/handler"
	"felix-frases-api/internal/adapters/repository"
	"felix-frases-api/internal/core/service"
)

// enableCORS middleware para permitir requisições do frontend
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Permite requisições de qualquer origem
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Responde OPTIONS (preflight request)
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func main() {
	// Inicializa o repositório (adapter)
	fraseRepo := repository.NewInMemoryFraseRepository()

	// Inicializa o serviço (core/domain)
	fraseService := service.NewFraseService(fraseRepo)

	// Inicializa o handler HTTP (adapter)
	fraseHandler := handler.NewFraseHandler(fraseService)

	// Configura as rotas com CORS
	http.HandleFunc("/api/frase", enableCORS(fraseHandler.GetFraseAleatoria))
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Obtém a porta da variável de ambiente (para deploy em cloud)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Inicia o servidor
	log.Printf("Servidor iniciado na porta :%s", port)
	log.Printf("CORS habilitado para permitir requisições do frontend")
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
