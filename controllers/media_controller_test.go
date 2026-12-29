package controllers

import (
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func mediaRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "url", "type"}).AddRow(1, "logo.png", "image")
}

func TestGetMedia(t *testing.T) { checkList(t, GetMedia, "media", mediaRows(), "logo.png") }

func TestGetMediaByID(t *testing.T) { checkGet(t, GetMediaByID, "media", mediaRows(), "logo.png") }

func TestCreateMedia(t *testing.T) {
	checkCreate(t, CreateMedia, "media", `{"url":"logo.png","type":"image"}`, `{"url":"logo.png"}`, `{"type":"image"}`, `{"url":"logo.png","type":"`+strings.Repeat("x", 51)+`"}`)
}

func TestDeleteMedia(t *testing.T) { checkDelete(t, DeleteMedia, "media") }
