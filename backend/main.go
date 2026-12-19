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

type apiServer struct {
	*http.ServeMux
	qrSigner *qrpass.Signer
}

func run(args []string) error {
	if len(args) == 1 && args[0] == "init-qr-key" {
		return initQRKey()
	}
	checkOnly := len(args) == 1 && args[0] == "check-qr-key"
	var api *apiServer
	if len(args) == 0 || checkOnly {
		signer, err := loadQRSigner()
		if err != nil {
			return fmt.Errorf("initialize QR signing: %w", err)
		}
		api = &apiServer{ServeMux: http.NewServeMux(), qrSigner: signer}
		if err := api.checkQRKey(); err != nil {
			return fmt.Errorf("check QR signing: %w", err)
		}
		if checkOnly {
			log.Print("Ed25519 QR signature verified")
			return nil
		}
	} else if len(args) != 3 || (args[0] != "create-employee" && args[0] != "create-admin") {
		return errors.New("usage: go run . [init-qr-key | check-qr-key | create-employee EMAIL NAME | create-admin EMAIL NAME]")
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
	return api.serve(service)
}

// Exercise the configured key without issuing a pass or logging a token.
func (api *apiServer) checkQRKey() error {
	const roomID = 1
	token, _, err := api.qrSigner.Sign(roomID, time.Now())
	if err != nil {
		return err
	}
	_, err = qrpass.Verify(api.qrSigner.PublicKey(), token, roomID, time.Now())
	return err
}

func (api *apiServer) serve(service *auth.Service) error {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	auth.Register(api.ServeMux, service, os.Getenv("COOKIE_SECURE") != "false", api.qrSigner)
	api.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
	})

	server := &http.Server{
		Addr:              addr,
		Handler:           api,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Listening on %s", addr)
	return server.ListenAndServe()
}
