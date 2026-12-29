package controllers

import (
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func pageRows(title string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "title", "content"}).AddRow(1, title, "Body")
}

func TestGetPages(t *testing.T) {
	checkList(t, GetPages, "pages", pageRows("Home").AddRow(2, "About", "Text"), "About")
}

func TestGetPage(t *testing.T) {
	checkGet(t, GetPage, "pages", pageRows("Home"), "Home")
}

func TestCreatePage(t *testing.T) {
	checkCreate(t, CreatePage, "pages", `{"id":99,"title":"Home","content":"Body"}`, `{"title":"Home"}`, `{"content":"Body","title":"`+strings.Repeat("a", 256)+`"}`)
}

func TestUpdatePage(t *testing.T) {
	f := setupController(t)
	f.router.PUT("/:id", UpdatePage)
	f.request("PUT", "/bad", "{}", 400)
	f.mock.ExpectQuery("SELECT .*pages").WillReturnRows(ids())
	f.request("PUT", "/9", "{}", 404)
	for _, body := range []string{"{}", `{"content":""}`, `{"id":3}`} {
		f.mock.ExpectQuery("SELECT .*pages").WillReturnRows(pageRows("Home"))
		f.request("PUT", "/1", body, 400)
	}
	f.mock.ExpectQuery("SELECT .*pages").WillReturnRows(pageRows("Home"))
	f.mock.ExpectBegin()
	f.mock.ExpectQuery("UPDATE .*pages.*RETURNING").WillReturnRows(pageRows("New"))
	f.mock.ExpectCommit()
	require.Contains(t, f.request("PUT", "/1", `{"title":"New"}`, 200), `"title":"New"`)
	f.mock.ExpectQuery("SELECT .*pages").WillReturnRows(pageRows("Home"))
	f.mock.ExpectBegin()
	f.mock.ExpectQuery("UPDATE .*pages").WillReturnError(dbFailure)
	f.mock.ExpectRollback()
	f.request("PUT", "/1", `{"content":"Changed"}`, 500)
}

func TestDeletePage(t *testing.T) { checkDelete(t, DeletePage, "pages") }
