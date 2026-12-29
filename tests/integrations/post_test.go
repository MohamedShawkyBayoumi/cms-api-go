package integration

import (
	"encoding/json"
	"fmt"
	"testing"

	"cms-backend/models"
	"github.com/stretchr/testify/require"
)

func TestPostIntegration(t *testing.T) {
	a := setup(t)
	item := a.createMedia()
	body := fmt.Sprintf(`{"title":"Go Basics","author":"Ada","content":"Body","media_ids":[%d]}`, item.ID)
	var post models.Post
	require.NoError(t, json.Unmarshal(a.request("POST", "/posts", body, 201), &post))
	require.NotZero(t, post.ID)
	path := fmt.Sprintf("/posts/%d", post.ID)
	read := func() models.Post {
		t.Helper()
		var got models.Post
		require.NoError(t, json.Unmarshal(a.request("GET", path, "", 200), &got))
		return got
	}
	linked := read()
	require.Len(t, linked.Media, 1)
	require.Equal(t, item.ID, linked.Media[0].ID)
	a.count("post_media", 1)

	// Each decoy matches only one of the two filters.
	a.request("POST", "/posts", `{"title":"Go Basics","author":"Lin","content":"Body"}`, 201)
	a.request("POST", "/posts", `{"title":"SQL","author":"Ada","content":"Body"}`, 201)
	var filtered []models.Post
	require.NoError(t, json.Unmarshal(a.request("GET", "/posts?title=go%20b&author=Ada", "", 200), &filtered))
	require.Len(t, filtered, 1)
	require.Equal(t, post.ID, filtered[0].ID)

	a.request("PUT", path, `{"title":"Rollback","media_ids":[99999]}`, 400)
	require.Equal(t, "Go Basics", read().Title)
	a.request("PUT", path, `{"title":"Updated"}`, 200)
	require.Len(t, read().Media, 1)
	a.request("PUT", path, `{"media_ids":[]}`, 200)
	a.count("post_media", 0)
	a.request("PUT", path, body, 200)
	a.count("post_media", 1)
	a.request("DELETE", path, "", 200)
	a.request("GET", path, "", 404)
	a.count("post_media", 0)
	a.count("media", 1)
	a.count("posts", 2)
}
