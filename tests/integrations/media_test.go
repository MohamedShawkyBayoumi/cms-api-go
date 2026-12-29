package integration

import (
	"encoding/json"
	"fmt"
	"testing"

	"cms-backend/models"
	"github.com/stretchr/testify/require"
)

func (a api) createMedia() models.Media {
	a.t.Helper()
	var item models.Media
	require.NoError(a.t, json.Unmarshal(a.request("POST", "/media", `{"url":"https://example.com/test.jpg","type":"image"}`, 201), &item))
	require.NotZero(a.t, item.ID)
	require.Equal(a.t, "https://example.com/test.jpg", item.URL)
	require.Equal(a.t, "image", item.Type)
	return item
}

func TestMediaIntegration(t *testing.T) {
	a := setup(t)
	a.request("POST", "/media", `{"type":"image"}`, 400)
	require.JSONEq(t, "[]", string(a.request("GET", "/media", "", 200)))
	item := a.createMedia()
	path := fmt.Sprintf("/media/%d", item.ID)
	var items []models.Media
	require.NoError(t, json.Unmarshal(a.request("GET", "/media", "", 200), &items))
	require.Len(t, items, 1)
	require.Equal(t, item.ID, items[0].ID)
	var got models.Media
	require.NoError(t, json.Unmarshal(a.request("GET", path, "", 200), &got))
	require.Equal(t, item.URL, got.URL)
	a.request("DELETE", path, "", 200)
	a.request("GET", path, "", 404)
	a.count("media", 0)
}
