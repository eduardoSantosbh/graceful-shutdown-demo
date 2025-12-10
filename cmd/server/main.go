package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	// Captura sinais de encerramento (Ctrl+C, kill, etc.).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Canal para aguardar a finalização do worker em background.
	workerDone := make(chan struct{})

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/work", slowWorkHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	var wg sync.WaitGroup

	// Worker simples que simula rotina de limpeza/metricas em background.
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(workerDone)
		backgroundWorker(ctx)
	}()

	log.Println("Servidor iniciado em :8080")
	log.Println("Endpoints: /health e /work")

	// Inicia o servidor HTTP em uma goroutine para podermos aguardar sinais.
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("erro ao iniciar servidor: %v", err)
		}
	}()

	// Aguarda sinal de encerramento.
	<-ctx.Done()
	log.Println("Sinal recebido, iniciando graceful shutdown...")

	// Cria contexto com timeout para shutdown.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Pede para o servidor parar de aceitar novas conexões e finalizar as atuais.
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown forçado (algumas requisições podem ser abortadas): %v", err)
	} else {
		log.Println("Servidor HTTP finalizado com sucesso")
	}

	// Aguarda worker de background encerrar.
	wg.Wait()
	log.Println("Worker em background finalizado, saindo.")
	<-workerDone
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

func slowWorkHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Iniciando trabalho lento...")
	select {
	case <-time.After(5 * time.Second):
		fmt.Fprintln(w, "trabalho concluído com sucesso")
	case <-r.Context().Done():
		// Contexto cancelado quando o servidor entra em shutdown.
		http.Error(w, "requisição cancelada (shutdown em andamento)", http.StatusRequestTimeout)
	}
}

func backgroundWorker(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Println("[worker] fazendo rotina periódica...")
		case <-ctx.Done():
			log.Println("[worker] encerrando com segurança")
			return
		}
	}
}
