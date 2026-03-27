package app

import (
	"log/slog"
	"time"

	grpcapp "github.com/NikRo12/gRPC-App/internal/app/grpc"
	storageapp "github.com/NikRo12/gRPC-App/internal/app/storage"
	"github.com/NikRo12/gRPC-App/internal/services/auth"
	"github.com/NikRo12/gRPC-App/internal/storage/psql"
)

type App struct {
	Storage    *storageapp.StorageApp
	GRPCServer *grpcapp.App
}

func New(
	log *slog.Logger,
	grpcPort int,
	storagePath string,
	tokenTTL time.Duration,
) *App {
	s, err := psql.New(storagePath)
	if err != nil {
		panic(err)
	}

	storage := storageapp.New(s)

	authService := auth.New(log, s, s, s, s, tokenTTL)

	grpcApp := grpcapp.New(log, authService, grpcPort)

	return &App{
		Storage:    storage,
		GRPCServer: grpcApp,
	}
}
