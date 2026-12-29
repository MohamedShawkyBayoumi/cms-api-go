package controllers

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func postRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "title", "content", "author"}).AddRow(1, "Go", "Body", "Ada")
}

func expectPostMedia(m sqlmock.Sqlmock) {
	m.ExpectQuery("SELECT .*post_media").WillReturnRows(sqlmock.NewRows([]string{"post_id", "media_id"}).AddRow(1, 1))
	m.ExpectQuery("SELECT .*media").WillReturnRows(mediaRows())
}

func TestGetPosts(t *testing.T) {
	f := setupController(t)
	f.router.GET("/", GetPosts)
	f.mock.ExpectQuery("SELECT .*posts").WillReturnRows(postRows())
	expectPostMedia(f.mock)
	require.Contains(t, f.request("GET", "/", "", 200), "logo.png")
	f.mock.ExpectQuery("SELECT .*posts").WillReturnError(dbFailure)
	f.request("GET", "/", "", 500)
}

func TestGetPostsWithFilters(t *testing.T) {
	f := setupController(t)
	f.router.GET("/", GetPosts)
	f.mock.ExpectQuery("SELECT .*title ILIKE .*AND author =").WithArgs("%Go%", "Ada").WillReturnRows(ids())
	require.JSONEq(t, "[]", f.request("GET", "/?title=Go&author=Ada", "", 200))
}

func TestGetPost(t *testing.T) {
	f := setupController(t)
	f.router.GET("/:id", GetPost)
	f.request("GET", "/bad", "", 400)
	f.mock.ExpectQuery("SELECT .*posts").WithArgs(1, 1).WillReturnRows(postRows())
	expectPostMedia(f.mock)
	require.Contains(t, f.request("GET", "/1", "", 200), "logo.png")
	f.mock.ExpectQuery("SELECT .*posts").WillReturnRows(ids())
	f.request("GET", "/9", "", 404)
	f.mock.ExpectQuery("SELECT .*posts").WillReturnError(dbFailure)
	f.request("GET", "/1", "", 500)
}

func TestCreatePost(t *testing.T) {
	checkCreate(t, CreatePost, "posts", `{"title":"Go","content":"Body","author":"Ada"}`, `{"title":"Go"}`, `{"title":"Go","content":"Body","media_ids":[1,1]}`)
}

func TestCreatePostWithMedia(t *testing.T) {
	f := setupController(t)
	f.router.POST("/", CreatePost)
	body := `{"title":"Go","content":"Body","media_ids":[1]}`
	f.mock.ExpectBegin()
	f.mock.ExpectQuery("SELECT .*media").WillReturnRows(mediaRows())
	f.mock.ExpectQuery("INSERT INTO .*posts").WillReturnRows(ids().AddRow(2))
	f.mock.ExpectExec("INSERT INTO .*post_media").WithArgs(2, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	f.mock.ExpectCommit()
	require.Contains(t, f.request("POST", "/", body, 201), "logo.png")
	f.mock.ExpectBegin()
	f.mock.ExpectQuery("SELECT .*media").WillReturnRows(ids())
	f.mock.ExpectRollback()
	f.request("POST", "/", body, 400)
	f.mock.ExpectBegin()
	f.mock.ExpectQuery("SELECT .*media").WillReturnError(dbFailure)
	f.mock.ExpectRollback()
	f.request("POST", "/", body, 500)
}

func TestUpdatePost(t *testing.T) {
	f := setupController(t)
	f.router.PUT("/:id", UpdatePost)
	body := `{"title":"New"}`
	f.request("PUT", "/0", body, 400)
	f.request("PUT", "/1", "{}", 400)
	f.mock.ExpectBegin()
	f.mock.ExpectQuery("SELECT .*posts.*FOR UPDATE").WillReturnRows(ids())
	f.mock.ExpectRollback()
	f.request("PUT", "/9", body, 404)
	f.mock.ExpectBegin()
	f.mock.ExpectQuery("SELECT .*posts.*FOR UPDATE").WillReturnRows(postRows())
	f.mock.ExpectExec("UPDATE .*posts").WillReturnResult(sqlmock.NewResult(0, 1))
	f.mock.ExpectQuery("SELECT .*media").WillReturnRows(mediaRows())
	f.mock.ExpectCommit()
	response := f.request("PUT", "/1", body, 200)
	require.Contains(t, response, "New")
	require.Contains(t, response, "logo.png")
	f.mock.ExpectBegin()
	f.mock.ExpectQuery("SELECT .*posts").WillReturnRows(postRows())
	f.mock.ExpectExec("UPDATE .*posts").WillReturnError(dbFailure)
	f.mock.ExpectRollback()
	f.request("PUT", "/1", body, 500)
}

func TestDeletePost(t *testing.T) { checkDelete(t, DeletePost, "posts") }

func TestUpdatePostMedia(t *testing.T) {
	f := setupController(t)
	f.router.PUT("/:id", UpdatePost)
	beginUpdate := func() {
		f.mock.ExpectBegin()
		f.mock.ExpectQuery("SELECT .*posts.*FOR UPDATE").WillReturnRows(postRows())
		f.mock.ExpectExec("UPDATE .*posts").WillReturnResult(sqlmock.NewResult(0, 1))
	}

	beginUpdate()
	f.mock.ExpectQuery("SELECT .*media").WillReturnRows(ids())
	f.mock.ExpectRollback()
	f.request("PUT", "/1", `{"media_ids":[99]}`, 400)

	beginUpdate()
	// GORM updates the parent timestamp when replacing the association.
	f.mock.ExpectExec("UPDATE .*posts").WillReturnResult(sqlmock.NewResult(0, 1))
	f.mock.ExpectExec("DELETE FROM .*post_media").WillReturnResult(sqlmock.NewResult(0, 1))
	f.mock.ExpectCommit()
	require.Contains(t, f.request("PUT", "/1", `{"media_ids":[]}`, 200), `"media":[]`)
}
