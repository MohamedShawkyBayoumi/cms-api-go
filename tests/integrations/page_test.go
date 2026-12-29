package integration

import (
	"encoding/json"
	"fmt"
	"testing"

	"cms-backend/models"
	"github.com/stretchr/testify/require"
)

func TestPageIntegration(t *testing.T) {
	a := setup(t)
	a.request("POST", "/pages", `{"title":"Missing content"}`, 400)
	var page models.Page
	require.NoError(t, json.Unmarshal(a.request("POST", "/pages", `{"title":"Home","content":"Welcome"}`, 201), &page))
	require.NotZero(t, page.ID)
	path := fmt.Sprintf("/pages/%d", page.ID)
	a.request("PUT", path, `{"title":"About"}`, 200)
	var got models.Page
	require.NoError(t, json.Unmarshal(a.request("GET", path, "", 200), &got))
	require.Equal(t, "About", got.Title)
	require.Equal(t, "Welcome", got.Content)
	require.Contains(t, string(a.request("GET", "/pages", "", 200)), "About")
	a.request("DELETE", path, "", 200)
	a.request("GET", path, "", 404)
	a.count("pages", 0)
}
