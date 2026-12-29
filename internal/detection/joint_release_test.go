package detection_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/danielrpof/drop-tracker/internal/db/sqlc"
	"github.com/danielrpof/drop-tracker/internal/deezer"
	"github.com/danielrpof/drop-tracker/internal/detection"
	"github.com/danielrpof/drop-tracker/internal/musicbrainz"
	"github.com/danielrpof/drop-tracker/internal/testutil"
	"github.com/danielrpof/drop-tracker/internal/watchlist"
)

// TestDetect_JointReleaseReachesEveryWatchedArtist pins ADR 0005: a release two
// watched artists share stays one event (one alert) but dates both of them.
func TestDetect_JointReleaseReachesEveryWatchedArtist(t *testing.T) {
	const oldDate, jointDate = "2001-01-01", "2002-02-02"

	sources := []struct {
		name   string
		detect func(d *detection.Detector, e watchlist.Entry, ownID, jointID int64) (int, error)
	}{
		{"deezer", func(d *detection.Detector, e watchlist.Entry, ownID, jointID int64) (int, error) {
			return d.DetectDeezer(context.Background(), testLogger(), e, []deezer.Album{
				{ID: ownID, Title: "Own", RecordType: "album", ReleaseDate: oldDate},
				{ID: jointID, Title: "Joint", RecordType: "album", ReleaseDate: jointDate},
			})
		}},
		{"musicbrainz", func(d *detection.Detector, e watchlist.Entry, ownID, jointID int64) (int, error) {
			return d.DetectMusicBrainz(context.Background(), testLogger(), e, []musicbrainz.ReleaseGroup{
				{MBID: e.MBID + "-own", Title: "Own", PrimaryType: "Album", FirstReleaseDate: oldDate},
				{MBID: "joint-group", Title: "Joint", PrimaryType: "Album", FirstReleaseDate: jointDate},
			})
		}},
	}

	for _, src := range sources {
		t.Run(src.name, func(t *testing.T) {
			pool := testutil.NewIsolatedTestPool(t, "joint_release_"+src.name)
			ctx := context.Background()
			q := sqlc.New(pool)
			svc := watchlist.NewService(q)
			d := detection.New(q, fakeRecordingSource{}, &fakeReleaseDetailSource{})

			a := addWatched(t, svc, "11111111-1111-1111-1111-111111111111", "Joint Artist A")
			b := addWatched(t, svc, "22222222-2222-2222-2222-222222222222", "Joint Artist B")

			if n, err := src.detect(d, a, 1, 99); err != nil || n != 2 {
				t.Fatalf("detect A = %d, %v; want 2, nil", n, err)
			}
			// Twice: re-polling must neither fail nor duplicate the link.
			for i, want := range []int{1, 0} {
				if n, err := src.detect(d, b, 2, 99); err != nil || n != want {
					t.Fatalf("detect B pass %d = %d, %v; want %d, nil", i+1, n, err, want)
				}
			}

			assertCount(t, pool, "events for the joint release", 1, "SELECT count(*) FROM events WHERE title = 'Joint'")
			assertCount(t, pool, "links", 1, "SELECT count(*) FROM event_artists")

			entries, err := svc.List(ctx)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if len(entries) != 2 {
				t.Fatalf("List returned %d entries, want 2", len(entries))
			}
			for _, e := range entries {
				if e.LatestReleaseDate == nil || *e.LatestReleaseDate != jointDate {
					t.Errorf("%s LatestReleaseDate = %v, want %s", e.Name, e.LatestReleaseDate, jointDate)
				}
			}

			// GetWatchlistEntry has its own copy of the projection.
			row, err := q.GetWatchlistEntry(ctx, b.ID)
			if err != nil {
				t.Fatalf("GetWatchlistEntry: %v", err)
			}
			if row.LatestReleaseDate == nil || *row.LatestReleaseDate != jointDate {
				t.Errorf("GetWatchlistEntry LatestReleaseDate = %v, want %s", row.LatestReleaseDate, jointDate)
			}
		})
	}
}

// An upcoming joint release must reach both artists' next_release_date too.
func TestDetect_JointUpcomingReleaseReachesEveryWatchedArtist(t *testing.T) {
	pool := testutil.NewIsolatedTestPool(t, "joint_release_upcoming")
	ctx := context.Background()
	q := sqlc.New(pool)
	svc := watchlist.NewService(q)
	d := detection.New(q, fakeRecordingSource{}, &fakeReleaseDetailSource{})

	albums := []deezer.Album{{ID: 99, Title: "Joint", RecordType: "album", ReleaseDate: "2999-01-01"}}
	for _, e := range []watchlist.Entry{
		addWatched(t, svc, "11111111-1111-1111-1111-111111111111", "Joint Artist A"),
		addWatched(t, svc, "22222222-2222-2222-2222-222222222222", "Joint Artist B"),
	} {
		if _, err := d.DetectDeezer(ctx, testLogger(), e, albums); err != nil {
			t.Fatalf("DetectDeezer %s: %v", e.Name, err)
		}
		row, err := q.GetWatchlistEntry(ctx, e.ID)
		if err != nil {
			t.Fatalf("GetWatchlistEntry: %v", err)
		}
		if row.NextReleaseDate == nil || *row.NextReleaseDate != "2999-01-01" || row.LatestReleaseDate != nil {
			t.Errorf("%s next = %v, latest = %v; want 2999-01-01, nil", e.Name, row.NextReleaseDate, row.LatestReleaseDate)
		}
	}
}

func addWatched(t *testing.T, svc *watchlist.Service, mbid, name string) watchlist.Entry {
	t.Helper()
	e, err := svc.Add(context.Background(), watchlist.AddParams{MBID: mbid, Name: name})
	if err != nil {
		t.Fatalf("Add %s: %v", name, err)
	}
	return e
}

func assertCount(t *testing.T, pool *pgxpool.Pool, what string, want int, query string) {
	t.Helper()
	var got int
	if err := pool.QueryRow(context.Background(), query).Scan(&got); err != nil {
		t.Fatalf("count %s: %v", what, err)
	}
	if got != want {
		t.Errorf("%s = %d, want %d", what, got, want)
	}
}
