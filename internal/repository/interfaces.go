package repository

import (
	"context"
	"shipping-service/internal/domain"
)

// CourierRepository mengelola data profil kurir di PostgreSQL
type CourierRepository interface {
	GetAvailableCouriersByZone(ctx context.Context, zone string) ([]domain.Courier, error)
	UpdateCourierStatus(ctx context.Context, courierID string, isAvailable bool) error
}

// GPSRepository mengelola koordinat GPS real-time di MongoDB
type GPSRepository interface {
	GetLatestLocation(ctx context.Context, courierID string) (domain.Location, error)
	UpdateLocation(ctx context.Context, courierID string, loc domain.Location) error
}

// ExternalServiceClient untuk berbicara dengan Inventory & Tracking Service
type ExternalServiceClient interface {
	NotifyInventory(ctx context.Context, orderID string) error
	UpdateTrackingStatus(ctx context.Context, orderID string, status string) error
}