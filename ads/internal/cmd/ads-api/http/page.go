package http

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

const maxPageSize = 100

// pageLimit reads the limit parameter. It returns 0, meaning no limit, when it is absent.
func pageLimit(q url.Values) (int, error) {
	raw := q.Get("limit")
	if raw == "" {
		return 0, nil
	}

	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 1 || limit > maxPageSize {
		return 0, fmt.Errorf("must be a number between 1 and %d", maxPageSize)
	}

	return limit, nil
}

// encodeCursor hides the content of the cursor, so that clients send it back as is rather than build their own.
func encodeCursor(cursor domain.AdCursor) string {
	return base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, "%d:%d", cursor.CreatedAt.UnixMicro(), cursor.ID))
}

// pageCursor reads the cursor parameter. It returns nil, meaning the first page, when it is absent.
func pageCursor(q url.Values) (*domain.AdCursor, error) {
	raw := q.Get("cursor")
	if raw == "" {
		return nil, nil
	}

	errInvalid := errors.New("must be the next_cursor of a previous answer")

	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, errInvalid
	}

	var createdAt, id int64
	if _, err := fmt.Sscanf(string(decoded), "%d:%d", &createdAt, &id); err != nil || createdAt < 0 {
		return nil, errInvalid
	}

	return &domain.AdCursor{CreatedAt: time.UnixMicro(createdAt), ID: domain.AdID(id)}, nil
}
