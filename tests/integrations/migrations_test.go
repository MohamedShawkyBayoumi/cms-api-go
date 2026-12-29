package integration

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSQLMigrations runs the SQL files independently of GORM AutoMigrate.
func TestSQLMigrations(t *testing.T) {
	db := testSchema(t)
	run := func(file string) {
		t.Helper()
		sql, err := os.ReadFile("../../migrations/" + file + ".sql")
		require.NoError(t, err)
		require.NoError(t, db.Exec(string(sql)).Error, file)
	}
	run("000001_create_pages_table.up")
	run("000002_create_media_table.up")
	run("000003_create_posts_table.up")
	for _, table := range []string{"pages", "posts", "media", "post_media"} {
		require.True(t, db.Migrator().HasTable(table), table)
	}
	require.NoError(t, db.Exec("INSERT INTO posts (title, content) VALUES ('One','A'), ('Two','B')").Error)
	require.NoError(t, db.Exec("INSERT INTO media (url, type) VALUES ('a.png','image')").Error)
	require.NoError(t, db.Exec("INSERT INTO post_media (post_id,media_id) VALUES (1,1),(2,1)").Error)
	require.NoError(t, db.Exec("DELETE FROM posts WHERE id=1").Error)
	var count int64
	require.NoError(t, db.Table("post_media").Count(&count).Error)
	require.EqualValues(t, 1, count)
	require.NoError(t, db.Exec("DELETE FROM media WHERE id=1").Error)
	require.NoError(t, db.Table("post_media").Count(&count).Error)
	require.Zero(t, count)

	run("000003_create_posts_table.down")
	run("000002_create_media_table.down")
	run("000001_create_pages_table.down")
	require.NoError(t, db.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema=current_schema()").Scan(&count).Error)
	require.Zero(t, count)
}
