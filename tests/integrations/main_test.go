package integration

import (
	"fmt"
	"net"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"cms-backend/models"
	"cms-backend/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type api struct {
	t      *testing.T
	db     *gorm.DB
	router *gin.Engine
}

func setup(t *testing.T) api {
	t.Helper()
	tx := testSchema(t)
	require.NoError(t, tx.AutoMigrate(&models.Page{}, &models.Media{}, &models.Post{}))
	gin.SetMode(gin.TestMode)
	router := gin.New()
	routes.InitializeRoutes(router, tx)
	return api{t, tx, router}
}

func testSchema(t *testing.T) *gorm.DB {
	t.Helper()
	if testing.Short() {
		t.Skip("PostgreSQL integration test")
	}
	env, err := godotenv.Read("../../.env.test")
	if !os.IsNotExist(err) {
		require.NoError(t, err)
	}
	get := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		if v := env[key]; v != "" {
			return v
		}
		return fallback
	}
	name := get("TEST_DB_NAME", "cms_test")
	require.True(t, strings.HasSuffix(name, "_test"), "TEST_DB_NAME must end in _test")
	dsn := url.URL{Scheme: "postgres", Host: net.JoinHostPort(get("TEST_DB_HOST", "127.0.0.1"), get("TEST_DB_PORT", "5432")), User: url.UserPassword(get("TEST_DB_USER", "postgres"), get("TEST_DB_PASSWORD", "postgres")), Path: "/" + name, RawQuery: "sslmode=disable&connect_timeout=5"}
	db, err := gorm.Open(postgres.Open(dsn.String()), &gorm.Config{})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })

	// Each test owns a schema inside a transaction. Rollback removes the schema
	// and all its data even if an assertion fails. Never truncate shared tables.
	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { require.NoError(t, tx.Rollback().Error) })
	var actual string
	require.NoError(t, tx.Raw("SELECT current_database()").Scan(&actual).Error)
	require.Equal(t, name, actual)
	schema := fmt.Sprintf("cms_run_%d", time.Now().UnixNano())
	require.NoError(t, tx.Exec("CREATE SCHEMA "+schema).Error)
	require.NoError(t, tx.Exec("SET LOCAL search_path TO "+schema).Error)
	return tx
}

func (a api) request(method, path, body string, status int) []byte {
	a.t.Helper()
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)
	require.Equal(a.t, status, w.Code, w.Body.String())
	return w.Body.Bytes()
}

func (a api) count(table string, want int64) {
	a.t.Helper()
	var n int64
	require.NoError(a.t, a.db.Table(table).Count(&n).Error)
	require.Equal(a.t, want, n, table)
}
