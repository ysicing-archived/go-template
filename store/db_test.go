package store

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ysicing/go-template/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func openSQLiteTestDB(t *testing.T, dsn string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite test db: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func TestInitDBRejectsSQLite(t *testing.T) {
	_, err := InitDB("sqlite", ":memory:", "error")
	if err == nil {
		t.Fatal("expected sqlite to be rejected")
	}
	if !strings.Contains(err.Error(), "unsupported database driver") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVerifySQLiteWritable_AllowsWritableDatabase(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db := openSQLiteTestDB(t, dbPath)
	if err := model.Migrate(db); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if err := VerifySQLiteWritable(db); err != nil {
		t.Fatalf("VerifySQLiteWritable() error = %v", err)
	}
}

func TestVerifySQLiteWritable_RejectsReadonlyDatabase(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	writable := openSQLiteTestDB(t, dbPath)
	if err := model.Migrate(writable); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	readonly := openSQLiteTestDB(t, "file:"+dbPath+"?mode=ro")
	if err := VerifySQLiteWritable(readonly); err == nil {
		t.Fatal("expected VerifySQLiteWritable() to fail for readonly sqlite database")
	}
}
