package utils

import (
	"errors"
	"net/url"
	"testing"

	"cms-backend/models"
	"github.com/stretchr/testify/require"
)

func TestDatabaseURL(t *testing.T) {
	t.Setenv("DB_PASSWORD", "a b@c#d")
	t.Setenv("DB_HOST", "db.example.com")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "cms_test")
	t.Setenv("DB_USER", "cms")
	for _, tc := range []struct{ env, override, want string }{
		{"development", "", "disable"},
		{"development", "require", "require"},
		{"production", "", "require"},
		{"production", "verify-full", "verify-full"},
		{"production", "verify-ca", "verify-ca"},
		{"production", "disable", ""},
		{"production", "prefer", ""},
		{"prod", "", ""},
	} {
		t.Run(tc.env+"/"+tc.override, func(t *testing.T) {
			t.Setenv("DB_SSLMODE", tc.override)
			dsn, err := databaseURL(tc.env)
			if tc.want == "" {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			u, err := url.Parse(dsn)
			require.NoError(t, err)
			require.Equal(t, tc.want, u.Query().Get("sslmode"))
			require.Equal(t, "db.example.com:5433", u.Host)
			require.Equal(t, "/cms_test", u.Path)
			require.Equal(t, "cms", u.User.Username())
			password, _ := u.User.Password()
			require.Equal(t, "a b@c#d", password)
		})
	}
}

type recordingMigrator struct {
	calls [][]any
	err   error
}

func (m *recordingMigrator) AutoMigrate(values ...any) error {
	m.calls = append(m.calls, values)
	return m.err
}

func TestMigrateDevelopment(t *testing.T) {
	m := &recordingMigrator{}
	require.NoError(t, migrateDevelopment(m, "production"))
	require.Empty(t, m.calls)
	require.NoError(t, migrateDevelopment(m, "development"))
	require.Equal(t, [][]any{{&models.Page{}, &models.Post{}, &models.Media{}}}, m.calls)
	m.err = errors.New("schema failure")
	require.ErrorIs(t, migrateDevelopment(m, "development"), m.err)
}

func TestConnectDBRejectsInsecureProduction(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("DB_SSLMODE", "disable")
	db, err := ConnectDB()
	require.ErrorContains(t, err, "DB_SSLMODE")
	require.Nil(t, db)
}
