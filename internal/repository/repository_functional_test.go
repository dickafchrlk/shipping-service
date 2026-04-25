// File: internal/repository/repository_functional_test.go

//go:build functional

package repository_test

import (
	"testing"
)

func TestPostgresAndMongoConnection_Functional(t *testing.T) {
	// Di sinilah nanti kamu menulis kode sql.Open() untuk Postgres
	// dan mongo.Connect() untuk MongoDB.

	// Sengaja kita gagalkan (Failed) sesuai instruksi Tubes Tahap 2
	t.Errorf("Functional Test Failed: Infrastruktur DB belum jalan dan implementasi koneksi belum ada")
}