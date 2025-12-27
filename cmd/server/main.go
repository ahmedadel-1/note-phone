package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	notev1 "github.com/ahmedadel-1/note-phone/gen/note/v1"
	"github.com/ahmedadel-1/note-phone/internal/config"
	"github.com/ahmedadel-1/note-phone/internal/db"
	"github.com/ahmedadel-1/note-phone/internal/note"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.Load()
	if cfg.DBDriver == "" || cfg.DSN == "" {
		panic("DB_DRIVER and DSN must be set")
	}

	gdb, err := db.Open(cfg.DBDriver, cfg.DSN)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	if err := gdb.AutoMigrate(&note.Note{}); err != nil {
		log.Fatalf("failed to migrate db: %v", err)
	}

	repo := note.NewRepo(gdb)
	svc := note.NewService(repo)

	grpcServer := grpc.NewServer()
	notev1.RegisterNoteServiceServer(grpcServer, svc)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gw := runtime.NewServeMux()
	dialOpts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := notev1.RegisterNoteServiceHandlerFromEndpoint(ctx, gw, cfg.GRPCAddr, dialOpts); err != nil {
		log.Fatalf("failed to register note service handler: %v", err)
	}

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           gw,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("starting gRPC server on %s", cfg.GRPCAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	go func() {
		log.Printf("starting HTTP server on %s", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to listen and serve: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("shutting down servers...")
	grpcServer.GracefulStop()
	if err := httpServer.Shutdown(context.Background()); err != nil {
		log.Fatalf("failed to shutdown http server: %v", err)
	}

}
