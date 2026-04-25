// File: internal/service/dispatch_test.go
package service_test

import (
	// "context"
	"testing"

	"go.uber.org/mock/gomock"

	// Sesuaikan "shipping-service" dengan nama module di go.mod kamu
	"shipping-service/mocks"
)

func TestRequestAutomaticDispatch_Unit(t *testing.T) {
	// 1. Inisialisasi Gomock Controller
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 2. Buat objek mock dari interface Repository
	_ = mocks.NewMockCourierRepository(ctrl)
	_ = mocks.NewMockGPSRepository(ctrl)
	_ = mocks.NewMockExternalServiceClient(ctrl)

	// 3. (Opsional) Di sinilah nanti kamu menentukan ekspektasi (Behavior)
	// Contoh jika kode sudah ada:
	// mockCourierRepo.EXPECT().GetAvailableCouriersByZone(gomock.Any(), "Bandung").Return(..., nil)

	// 4. Sengaja kita gagalkan (Failed) sesuai instruksi Tubes Tahap 2
	// Karena struct DispatchService (implementasi asli) belum kita buat
	t.Errorf("Unit Test Failed [TDD]: Implementasi logika RequestAutomaticDispatch belum dibuat")
}