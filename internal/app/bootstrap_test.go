package app

import (
	"io"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/ysicing/go-template/model"
	"github.com/ysicing/go-template/store"

	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func openSQLiteTestDB(t *testing.T, dsn string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite test db: %v", err)
	}
	if err := model.Migrate(db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func TestInitDeps_SetsCache(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Database.DSN = testSQLiteDSN(t)

	log := zerolog.New(io.Discard)

	db := openSQLiteTestDB(t, cfg.Database.DSN)
	cache := store.NewMemoryCache()
	t.Cleanup(func() {
		_ = cache.Close()
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	deps := initDeps(t.Context(), db, cache, cfg, &log)
	if deps.Cache == nil {
		t.Fatal("expected deps.Cache to be initialized")
	}
	if deps.Cache != cache {
		t.Fatal("expected deps.Cache to reuse cache from initDBAndCache")
	}
}

func TestInitDepsInitializesTemplateModules(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Database.DSN = testSQLiteDSN(t)

	log := zerolog.New(io.Discard)

	db := openSQLiteTestDB(t, cfg.Database.DSN)
	cache := store.NewMemoryCache()
	t.Cleanup(func() {
		_ = cache.Close()
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	deps := initDeps(t.Context(), db, cache, cfg, &log)

	if deps.UserStore == nil {
		t.Fatal("expected user store to be initialized")
	}
	if deps.SettingStore == nil {
		t.Fatal("expected setting store to be initialized")
	}
	if deps.PointStore == nil {
		t.Fatal("expected point store to be initialized")
	}
	if deps.Services.Sessions == nil {
		t.Fatal("expected session service to be initialized")
	}
	if deps.Services.Auth == nil {
		t.Fatal("expected auth service to be initialized")
	}
}
