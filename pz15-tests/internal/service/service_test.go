package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepo struct {
	users map[string]User
}

func (r stubRepo) ByEmail(email string) (User, error) {
	u, ok := r.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func TestService_FindIDByEmail(t *testing.T) {
	repo := stubRepo{
		users: map[string]User{
			"admin@example.com": {ID: 1, Email: "admin@example.com"},
			"user@example.com":  {ID: 2, Email: "user@example.com"},
		},
	}
	svc := New(repo)

	t.Run("found", func(t *testing.T) {
		id, err := svc.FindIDByEmail("admin@example.com")
		require.NoError(t, err)
		assert.Equal(t, int64(1), id)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := svc.FindIDByEmail("none@example.com")
		assert.ErrorIs(t, err, ErrNotFound)
	})
}