package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ngurevaa/coworking-access-system/backend/internal/auth"
	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) == 1 && args[0] == "check-qr-key" {
		return checkQRKey()
	}
	if len(args) != 0 && (len(args) != 3 || (args[0] != "create-employee" && args[0] != "create-admin")) {
		return errors.New("usage: go run . [check-qr-key | create-employee EMAIL NAME | create-admin EMAIL NAME]")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("configure PostgreSQL: %w", err)
	}
	defer db.Close()
	if err := auth.Migrate(ctx, db); err != nil {
		return fmt.Errorf("initialize authentication schema: %w", err)
	}
	service, err := auth.NewService(auth.NewPostgresStore(db))
	if err != nil {
		return fmt.Errorf("initialize authentication: %w", err)
	}
	if len(args) != 0 {
		create, passwordVar := service.CreateEmployee, "EMPLOYEE_PASSWORD"
		if args[0] == "create-admin" {
			create, passwordVar = service.CreateAdmin, "ADMIN_PASSWORD"
		}
		if err := create(ctx, args[1], args[2], os.Getenv(passwordVar)); err != nil {
			return fmt.Errorf("%s: %w", args[0], err)
		}
		log.Print("Account created")
		return nil
	}
	cancel()
	return serve(service)
}

// Exercise the configured key without issuing a pass or logging a token.
func checkQRKey() error {
	signer, err := qrpass.NewSigner(os.Getenv("QR_SIGNING_SEED"))
	if err != nil {
		return fmt.Errorf("QR_SIGNING_SEED: %w", err)
	}
	const roomID = 1
	token, _, err := signer.Sign(roomID, time.Now())
	if err != nil {
		return err
	}
	if _, err := qrpass.Verify(signer.PublicKey(), token, roomID, time.Now()); err != nil {
		return err
	}
	log.Print("Ed25519 QR signature verified")
	return nil
}

func serve(service *auth.Service) error {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	mux := http.NewServeMux()
	auth.Register(mux, service, os.Getenv("COOKIE_SECURE") != "false")
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
	})

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Listening on %s", addr)
	return server.ListenAndServe()
}
