package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"igt-manager/internal/config"
	"igt-manager/internal/handler"
	"igt-manager/internal/repository"
	"igt-manager/internal/service"
	"igt-manager/internal/sysctrl"

	_ "modernc.org/sqlite"
)

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func runMigrations(db *sql.DB) error {

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	migrateCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := repository.RunMigrations(migrateCtx, db); err != nil {
		return err
	}

	return nil
}

func main() {
	db, err := sql.Open(config.DB_TYPE, config.DB_NAME)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	err = runMigrations(db)

	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	sysctrl := &sysctrl.SysCtrl{}
	gatewayService := service.NewGatewayService()

	statusHandler := handler.NewStatusHandler(gatewayService)
	statusHandler.RegisterRoutes(mux)

	commandHandler := handler.NewCommandHandler(gatewayService, sysctrl)
	commandHandler.RegisterRoutes(mux)

	userRepository := repository.NewUserRepository(db)
	loginService := service.NewLoginService(userRepository)
	loginHandler := handler.NewLoginHandler(loginService)
	loginHandler.RegisterRoutes(mux)

	protocolRepository := repository.NewProtocolRepository(db)
	protocolService := service.NewProtocolService(protocolRepository)
	protocolHandler := handler.NewProtocolHandler(protocolService)
	protocolHandler.RegisterRoutes(mux)

	portStr := fmt.Sprintf(":%d", config.SERVER_PORT)

	log.Printf("Starting igt-manager version %v on port %v\n", config.VERSION, portStr)
	log.Fatal(http.ListenAndServe(portStr, enableCORS(mux)))
}
