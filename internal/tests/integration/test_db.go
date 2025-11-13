package integration

import (
    "log"
    "time"
    "os"

    "github.com/joho/godotenv"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func SetupTestDB() *gorm.DB {
    _ = godotenv.Load()
    host := firstEnv("TEST_POSTGRES_HOST", "POSTGRES_HOST", "PGHOST", "HOST")
    if host == "" { host = "localhost" }
    port := firstEnv("TEST_POSTGRES_PORT", "POSTGRES_PORT", "PGPORT", "PORT")
    if port == "" { port = "5432" }
    user := firstEnv("TEST_POSTGRES_USER", "POSTGRES_USER", "PGUSER", "USER")
    if user == "" { user = "postgres" }
    pass := firstEnv("TEST_POSTGRES_PASSWORD", "POSTGRES_PASSWORD", "PGPASSWORD", "PASSWORD")
    if pass == "" { pass = "postgres" }
    dbname := firstEnv("TEST_POSTGRES_DB", "PGDATABASE")
    if dbname == "" { dbname = "auth_test" }
    dsn := "host=" + host + " user=" + user + " password=" + pass + " dbname=" + dbname + " port=" + port + " sslmode=disable TimeZone=UTC"
    var db *gorm.DB
    var err error
    for i := 0; i < 10; i++ {
        db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
        if err == nil {
            break
        }
        time.Sleep(time.Second)
    }
    if err != nil {
        log.Fatalf("Não foi possível conectar ao banco de teste: %v", err)
    }
    return db
}

func firstEnv(keys ...string) string {
    for _, k := range keys {
        if v := os.Getenv(k); v != "" { return v }
    }
    return ""
}

func CleanTables(db *gorm.DB) {
    db.Exec("TRUNCATE TABLE users RESTART IDENTITY CASCADE")
    db.Exec("TRUNCATE TABLE password_resets RESTART IDENTITY CASCADE")
    db.Exec("TRUNCATE TABLE organizations RESTART IDENTITY CASCADE")
    db.Exec("TRUNCATE TABLE organization_memberships RESTART IDENTITY CASCADE")
}
