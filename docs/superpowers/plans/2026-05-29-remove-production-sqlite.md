# Remove SQLite from Production Database Support Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Remove SQLite from production configuration and runtime database support while keeping SQLite available only in test helpers.

**Architecture:** Production startup will accept only PostgreSQL and MySQL database drivers. The shared database initialization path will reject `sqlite` with an explicit error, and configuration defaults/examples will point to PostgreSQL or MySQL instead of SQLite. Test helpers will keep using direct in-memory SQLite connections so unit tests stay isolated and fast without reintroducing SQLite into production code paths.

**Tech Stack:** Go, GORM, PostgreSQL driver, MySQL driver, sqlite test-only helpers

---

### Task 1: Remove SQLite from production config and startup defaults

**Files:**
- Modify: `internal/app/config.go`
- Modify: `config.example.yaml`
- Modify: `README.md`
- Test: `internal/app/config_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestDefaultConfigUsesPostgresOrMySQL(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Database.Driver == "sqlite" {
		t.Fatal("expected sqlite to be removed from production defaults")
	}
	if cfg.Database.Driver != "postgres" && cfg.Database.Driver != "mysql" {
		t.Fatalf("expected default driver to be postgres or mysql, got %q", cfg.Database.Driver)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/app -run TestDefaultConfigUsesPostgresOrMySQL -v`
Expected: FAIL because `DefaultConfig` still uses `sqlite`.

- [ ] **Step 3: Write minimal implementation**

```go
func DefaultConfig() *Config {
	return &Config{
		Database: DatabaseConfig{
			Driver: "postgres",
			DSN:    "host=127.0.0.1 user=go_template password=go_template dbname=go_template port=5432 sslmode=disable TimeZone=Asia/Shanghai",
		},
		// other fields unchanged
	}
}
```

Also update `config.example.yaml` to show `driver: "postgres"` and a MySQL example comment or section.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/app -run TestDefaultConfigUsesPostgresOrMySQL -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app/config.go internal/app/config_test.go config.example.yaml README.md
git commit -m "fix(config): 移除sqlite生产默认值"
```

### Task 2: Reject SQLite in production database initialization

**Files:**
- Modify: `store/db.go`
- Test: `store/db_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestInitDBRejectsSQLite(t *testing.T) {
	_, err := InitDB("sqlite", ":memory:", "error")
	if err == nil {
		t.Fatal("expected sqlite to be rejected")
	}
	if !strings.Contains(err.Error(), "unsupported database driver") {
		t.Fatalf("unexpected error: %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./store -run TestInitDBRejectsSQLite -v`
Expected: FAIL because `InitDB` still accepts sqlite.

- [ ] **Step 3: Write minimal implementation**

```go
func InitDB(driver, dsn, logLevel string) (*gorm.DB, error) {
	switch driver {
	case "postgres":
		dialector = postgres.Open(dsn)
	case "mysql":
		dialector = mysql.Open(dsn)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}
	// keep the rest of the function unchanged
}
```

Remove `sqlite`-specific runtime branches that are only needed for production initialization, but keep `VerifySQLiteWritable` as a helper for test-only sqlite usage.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./store -run TestInitDBRejectsSQLite -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add store/db.go store/db_test.go
git commit -m "fix(store): 禁止生产sqlite驱动"
```

### Task 3: Keep SQLite only in test helpers and align helper setup

**Files:**
- Modify: `handler/*/test_helpers_test.go`
- Modify: `internal/app/*_test.go`
- Modify: `store/*_test.go`
- Modify: `model/*_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestHandlerTestHelpersStillUseSQLiteMemory(t *testing.T) {
	// each helper should continue to open sqlite :memory: for isolated tests
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL until any helper that still calls `InitDB("sqlite", ...)` is moved to direct `gorm.Open(sqlite.Open(":memory:"))` or another sqlite-only test path.

- [ ] **Step 3: Write minimal implementation**

```go
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite test db: %v", err)
	}
	if err := model.Migrate(db); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	return db
}
```

Use this pattern in each test helper that currently depends on production `InitDB("sqlite", ...)`.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add handler internal store model
git commit -m "test(db): 保留sqlite测试辅助"
```

### Task 4: Refresh docs and validate the repository

**Files:**
- Modify: `README.md`
- Test: `go test ./...`

- [ ] **Step 1: Write the failing test**

```text
No new code test here; documentation must match the supported runtime drivers.
```

- [ ] **Step 2: Run test to verify it fails**

Run: `grep -RIn 'sqlite' README.md config.example.yaml internal/app store | head`
Expected: still shows production sqlite references before cleanup.

- [ ] **Step 3: Write minimal implementation**

Update prose so production setup mentions PostgreSQL/MySQL only, and mention SQLite only under tests or local helper usage.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add README.md
git commit -m "docs(db): 说明生产仅支持pg和mysql"
```
