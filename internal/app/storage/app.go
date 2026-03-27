package storageapp

import (
	"github.com/NikRo12/gRPC-App/internal/storage/psql"
)

type StorageApp struct {
	storage *psql.Storage
}

func New(storage *psql.Storage) *StorageApp {
	return &StorageApp{storage: storage}
}

func (sa *StorageApp) Stop() {
	sa.storage.Stop()
}
