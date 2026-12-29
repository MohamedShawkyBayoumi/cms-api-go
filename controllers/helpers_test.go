package controllers

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"cms-backend/utils"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

var dbFailure = errors.New("private database error")

type fixture struct {
	t      *testing.T
	router *gin.Engine
	mock   sqlmock.Sqlmock
}

func setupController(t *testing.T) fixture {
	t.Helper()
	r, db, m := utils.SetupRouterAndMockDB(t)
	conn, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		m.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, m.ExpectationsWereMet())
	})
	return fixture{t, r, m}
}

func (f fixture) request(method, path, body string, status int) string {
	f.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	response := w.Body.String()
	require.Equal(f.t, status, w.Code, response)
	require.True(f.t, json.Valid(w.Body.Bytes()), response)
	if status >= 400 {
		require.Contains(f.t, response, `"message":`)
		require.NotContains(f.t, response, dbFailure.Error())
	}
	return response
}

func ids() *sqlmock.Rows { return sqlmock.NewRows([]string{"id"}) }

func checkList(t *testing.T, handler gin.HandlerFunc, table string, rows *sqlmock.Rows, match string) {
	t.Helper()
	f := setupController(t)
	f.router.GET("/", handler)
	query := "SELECT .* FROM \"" + table + "\""
	f.mock.ExpectQuery(query).WillReturnRows(rows)
	require.Contains(t, f.request("GET", "/", "", 200), match)
	f.mock.ExpectQuery(query).WillReturnRows(ids())
	require.JSONEq(t, "[]", f.request("GET", "/", "", 200))
	f.mock.ExpectQuery(query).WillReturnError(dbFailure)
	f.request("GET", "/", "", 500)
}

func checkGet(t *testing.T, handler gin.HandlerFunc, table string, rows *sqlmock.Rows, match string) {
	t.Helper()
	f := setupController(t)
	f.router.GET("/:id", handler)
	for _, path := range []string{"/0", "/bad", "/-1", "/2147483648"} {
		f.request("GET", path, "", 400)
	}
	query := "SELECT .* FROM \"" + table + "\""
	f.mock.ExpectQuery(query).WithArgs(1, 1).WillReturnRows(rows)
	require.Contains(t, f.request("GET", "/1", "", 200), match)
	f.mock.ExpectQuery(query).WillReturnRows(ids())
	f.request("GET", "/9", "", 404)
	f.mock.ExpectQuery(query).WillReturnError(dbFailure)
	f.request("GET", "/1", "", 500)
}

func checkCreate(t *testing.T, handler gin.HandlerFunc, table, body string, invalid ...string) {
	t.Helper()
	f := setupController(t)
	f.router.POST("/", handler)
	for _, bad := range append(invalid, "{", "{}") {
		f.request("POST", "/", bad, 400)
	}
	query := "INSERT INTO \"" + table + "\""
	f.mock.ExpectBegin()
	f.mock.ExpectQuery(query).WillReturnRows(ids().AddRow(7))
	f.mock.ExpectCommit()
	require.Contains(t, f.request("POST", "/", body, 201), `"id":7`)
	f.mock.ExpectBegin()
	f.mock.ExpectQuery(query).WillReturnError(dbFailure)
	f.mock.ExpectRollback()
	f.request("POST", "/", body, 500)
}

func checkDelete(t *testing.T, handler gin.HandlerFunc, table string) {
	t.Helper()
	f := setupController(t)
	f.router.DELETE("/:id", handler)
	f.request("DELETE", "/bad", "", 400)
	for _, status := range []int{200, 404, 500} {
		if table == "pages" {
			f.mock.ExpectQuery("SELECT .*pages").WillReturnRows(ids().AddRow(1))
		}
		f.mock.ExpectBegin()
		del := f.mock.ExpectExec("DELETE FROM \"" + table + "\"").WithArgs(1)
		if status == 500 {
			del.WillReturnError(dbFailure)
			f.mock.ExpectRollback()
		} else {
			var count int64 = 1
			if status == 404 {
				count = 0
			}
			del.WillReturnResult(sqlmock.NewResult(0, count))
			f.mock.ExpectCommit()
		}
		response := f.request("DELETE", "/1", "", status)
		if status == 200 {
			require.Contains(t, response, "deleted")
		}
	}
}
