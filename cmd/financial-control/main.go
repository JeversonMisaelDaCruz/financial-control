package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"financial-control/internal/config"
	"financial-control/internal/dashboard"
	"financial-control/internal/database"
	"financial-control/internal/httpapi"
	"financial-control/internal/planning"
	"financial-control/internal/reports"
	"financial-control/internal/transactions"
)

func main() {
	cfg := config.Parse()
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("falha ao preparar banco de dados: %v", err)
	}
	defer db.Close()

	store := transactions.NewStore(db)
	if err := store.EnsureRecurrences(context.Background()); err != nil {
		log.Fatalf("falha ao preparar recorrências: %v", err)
	}
	router := httpapi.NewRouter(store, dashboard.NewStore(db), planning.NewStore(db), reports.NewStore(db))

	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("servidor local disponível em http://%s", cfg.Addr)
		log.Printf("banco de dados: %s", cfg.DBPath)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("falha ao iniciar servidor: %v", err)
		}
	}()

	<-ctx.Done()
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatalf("falha ao encerrar servidor: %v", err)
	}
	fmt.Println("servidor encerrado")
}
