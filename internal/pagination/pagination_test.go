package pagination_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/ddarvih/comments-sys/internal/apperr"
	"github.com/ddarvih/comments-sys/internal/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewToken_ParseToken_RoundTrip(t *testing.T) {
	t.Parallel()
	createdAt := time.Unix(0, 1_700_000_000_000_000_000)
	id := "default-comment-id"

	token := pagination.NewToken(createdAt, id)
	gotTime, gotID, err := pagination.ParseToken(token)

	require.NoError(t, err)
	assert.Equal(t, createdAt.UnixNano(), gotTime.UnixNano())
	assert.Equal(t, id, gotID)
}

func TestParseToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		token   string
		wantErr error
	}{
		{
			name:    "invalid_base64",
			token:   "not-valid-base64!!!",
			wantErr: apperr.ErrInvalidPageToken,
		},
		{
			name:    "empty_token",
			token:   "",
			wantErr: apperr.ErrInvalidPageToken,
		},
		{
			name:    "missing_separator",
			token:   base64.StdEncoding.EncodeToString([]byte("1700000000000000000")),
			wantErr: apperr.ErrInvalidPageToken,
		},
		{
			name:    "non_numeric_timestamp",
			token:   base64.StdEncoding.EncodeToString([]byte("notanumber:default-id")),
			wantErr: apperr.ErrInvalidPageToken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := pagination.ParseToken(tt.token)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
