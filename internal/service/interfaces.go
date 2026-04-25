package service

import (
	"context"
	"shipping-service/internal/domain"
)

type DispatchService interface {
	// Menjalankan algoritma penugasan otomatis
	RequestAutomaticDispatch(ctx context.Context, orderID string, zone string) (*domain.DispatchResult, error)
	
	// Memproses status saat paket sudah diambil kurir
	ConfirmPackagePickup(ctx context.Context, orderID string, courierID string) error
}