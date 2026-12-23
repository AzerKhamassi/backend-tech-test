package usecase_test

import (
	"database/sql"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/postgres"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

// newDatabase returns a DAO on a schema created for the test only. The test is skipped unless TEST_DATABASE_URL is set.
func newDatabase(t *testing.T) (*postgres.DAO, *sql.DB) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	admin, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = admin.Close() })

	_, err = admin.Exec("DROP SCHEMA IF EXISTS integration_test CASCADE; CREATE SCHEMA integration_test")
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = admin.Exec("DROP SCHEMA integration_test CASCADE") })

	dsn += "&search_path=integration_test"
	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	migrations, err := filepath.Glob("../dao/postgres/migrations/*.sql")
	require.NoError(t, err)
	require.NotEmpty(t, migrations)

	for _, path := range migrations {
		if strings.Contains(path, "seed") {
			continue
		}

		migration, err := os.ReadFile(path)
		require.NoError(t, err)
		_, err = db.Exec(string(migration))
		require.NoError(t, err, path)
	}

	dao, err := postgres.New(t.Context(), dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = dao.Close() })

	return dao, db
}

func count(t *testing.T, db *sql.DB, query string) int {
	t.Helper()

	var n int
	require.NoError(t, db.QueryRow(query).Scan(&n))

	return n
}

// together runs fn n times at once.
func together(n int, fn func(i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { fn(i) })
	}
	wg.Wait()
}

func TestIntegration_Quota(t *testing.T) {
	dao, db := newDatabase(t)
	createAd := usecase.NewCreateAdFunc(dao)
	req := usecase.CreateAdRequest{Title: "bike", PriceCents: 100, PhotoURL: "https://example.com/a.jpg", OwnerID: "00000000-0000-0000-0000-00000000000a"}

	// 20 requests at once, half of them with the same identifier in upper case.
	errs := make([]error, 20)
	together(len(errs), func(i int) {
		r := req
		if i%2 == 0 {
			r.OwnerID = "00000000-0000-0000-0000-00000000000A"
		}
		_, errs[i] = createAd(t.Context(), r)
	})

	refused := 0
	for _, err := range errs {
		if errors.As(err, new(usecase.QuotaExceededError)) {
			refused++
			continue
		}
		require.NoError(t, err)
	}
	assert.Equal(t, 15, refused)
	assert.Equal(t, 5, count(t, db, "SELECT count(*) FROM ads"))

	// Deleting an ad does not free a slot.
	var adID domain.AdID
	require.NoError(t, db.QueryRow("SELECT min(id) FROM ads").Scan(&adID))
	require.NoError(t, usecase.NewDeleteAdFunc(dao)(t.Context(), usecase.DeleteAdRequest{ID: adID, CallerID: req.OwnerID}))
	_, err := createAd(t.Context(), req)
	assert.ErrorAs(t, err, new(usecase.QuotaExceededError))

	// Imports ignore the quota, and other users have their own.
	_, err = usecase.NewImportAdsFunc(dao)(t.Context(), usecase.ImportAdsRequest{OwnerID: req.OwnerID, Ads: []usecase.ImportedAd{{Title: "car", PhotoURL: req.PhotoURL}}})
	require.NoError(t, err)
	other := req
	other.OwnerID = "00000000-0000-0000-0000-00000000000b"
	_, err = createAd(t.Context(), other)
	require.NoError(t, err)

	// The window is rolling: one slot opens when the oldest publication is 24 hours old.
	_, err = db.Exec("UPDATE ad_publications SET published_at = published_at - interval '24 hours' WHERE id = (SELECT min(id) FROM ad_publications)")
	require.NoError(t, err)
	_, err = createAd(t.Context(), req)
	require.NoError(t, err)
	_, err = createAd(t.Context(), req)
	assert.ErrorAs(t, err, new(usecase.QuotaExceededError))
}

func TestIntegration_Import(t *testing.T) {
	dao, db := newDatabase(t)
	importAds := usecase.NewImportAdsFunc(dao)
	req := usecase.ImportAdsRequest{
		OwnerID:        ownerID,
		IdempotencyKey: "key-1",
		Ads: []usecase.ImportedAd{
			{Title: "bike", PriceCents: 100, PhotoURL: "https://example.com/a.jpg"},
			{Title: "car", PriceCents: 200, PhotoURL: "https://example.com/b.jpg"},
		},
	}

	// The database refuses the second ad: the first one must not stay, and the key must still be usable.
	_, err := db.Exec("ALTER TABLE ads ADD CONSTRAINT no_car CHECK (title <> 'car')")
	require.NoError(t, err)
	_, err = importAds(t.Context(), req)
	require.Error(t, err)
	assert.Equal(t, 0, count(t, db, "SELECT count(*) FROM ads"))
	_, err = db.Exec("ALTER TABLE ads DROP CONSTRAINT no_car")
	require.NoError(t, err)

	// 10 retries at once create the ads only once, and all get the same answer.
	results := make([][]domain.AdID, 10)
	errs := make([]error, 10)
	together(len(results), func(i int) { results[i], errs[i] = importAds(t.Context(), req) })
	for i := range results {
		require.NoError(t, errs[i])
		assert.Len(t, results[i], 2)
		assert.Equal(t, results[0], results[i])
	}
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM ads"))

	changed := req
	changed.Ads = req.Ads[:1]
	_, err = importAds(t.Context(), changed)
	assert.ErrorIs(t, err, usecase.ErrIdempotencyKeyReused)

	other := req
	other.OwnerID = "00000000-0000-0000-0000-000000000002"
	_, err = importAds(t.Context(), other)
	require.NoError(t, err)
	assert.Equal(t, 4, count(t, db, "SELECT count(*) FROM ads"))
}

func TestIntegration_List(t *testing.T) {
	dao, db := newDatabase(t)
	listAds := usecase.NewListAdsFunc(dao)

	// 25 ads, of which 10 share the same creation date, as after an import.
	_, err := db.Exec(`INSERT INTO ads (title, price_cents, photo_url, user_id, created_at)
		SELECT 'bike ' || i, i, 'https://example.com/a.jpg', '00000000-0000-0000-0000-00000000000a', '2024-01-01'::timestamptz + greatest(i, 10) * interval '1 microsecond'
		FROM generate_series(1, 25) i`)
	require.NoError(t, err)

	all, err := listAds(t.Context(), usecase.ListAdsRequest{})
	require.NoError(t, err)
	require.Len(t, all.Ads, 25)
	assert.Nil(t, all.Next)

	// The pages put together are the full list, although ads are added and deleted meanwhile.
	var paged []domain.Ad
	req := usecase.ListAdsRequest{OwnerID: "00000000-0000-0000-0000-00000000000A", Title: "BIKE", Limit: 4}
	for {
		page, err := listAds(t.Context(), req)
		require.NoError(t, err)
		paged = append(paged, page.Ads...)

		if page.Next == nil {
			break
		}

		req.After = page.Next
		_, err = db.Exec("INSERT INTO ads (title, price_cents, photo_url, user_id) VALUES ('bike', 1, 'https://example.com/a.jpg', '00000000-0000-0000-0000-00000000000a')")
		require.NoError(t, err)
		_, err = db.Exec("DELETE FROM ads WHERE id = $1", int64(page.Next.ID))
		require.NoError(t, err)
	}
	assert.Equal(t, all.Ads, paged)

	// The furthest date a cursor can hold is still accepted by the database.
	_, err = listAds(t.Context(), usecase.ListAdsRequest{Limit: 1, After: &domain.AdCursor{CreatedAt: time.UnixMicro(math.MaxInt64), ID: 1}})
	require.NoError(t, err)
}

func TestIntegration_DatabaseChecks(t *testing.T) {
	_, db := newDatabase(t)

	for constraint, values := range map[string]string{
		"ads_title_not_blank":    "('  ', 1)",
		"ads_price_not_negative": "('bike', -1)",
	} {
		_, err := db.Exec("INSERT INTO ads (title, price_cents, photo_url, user_id) SELECT title, price, 'https://example.com/a.jpg', '00000000-0000-0000-0000-00000000000a' FROM (VALUES " + values + ") AS v(title, price)")
		assert.ErrorContains(t, err, constraint)
	}
}
