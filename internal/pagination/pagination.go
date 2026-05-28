package pagination

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ddarvih/comments-sys/internal/apperr"
)

const tokenSeparator = ":"

func NewToken(createdAt time.Time, id string) string {
	raw := fmt.Sprintf("%d%s%s", createdAt.UnixNano(), tokenSeparator, id)
	return base64.StdEncoding.EncodeToString([]byte(raw))
}

func ParseToken(token string) (createdAt time.Time, id string, err error) {
	b, decErr := base64.StdEncoding.DecodeString(token)
	if decErr != nil {
		return time.Time{}, "", apperr.ErrInvalidPageToken
	}

	parts := strings.SplitN(string(b), tokenSeparator, 2)
	if len(parts) != 2 {
		return time.Time{}, "", apperr.ErrInvalidPageToken
	}

	nano, parseErr := strconv.ParseInt(parts[0], 10, 64)
	if parseErr != nil {
		return time.Time{}, "", apperr.ErrInvalidPageToken
	}

	return time.Unix(0, nano), parts[1], nil
}
