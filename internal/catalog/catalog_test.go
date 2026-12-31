package catalog_test

import (
	"log"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/gabehf/koito/internal/catalog"
	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/db/sqlite"
	"github.com/gabehf/koito/internal/mbz"
	"github.com/gabehf/koito/internal/utils"
	_ "github.com/gabehf/koito/testing_init"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	mbzArtistData = map[uuid.UUID]*mbz.MusicBrainzArtist{
		uuid.MustParse("00000000-0000-0000-0000-000000000001"): {
			Name:     "ATARASHII GAKKO!",
			SortName: "Atarashii Gakko",
			Aliases: []mbz.MusicBrainzArtistAlias{
				{
					Name:    "新しい学校のリーダーズ",
					Type:    "Artist name",
					Primary: true,
				},
			},
		},
	}
	mbzReleaseGroupData = map[uuid.UUID]*mbz.MusicBrainzReleaseGroup{
		uuid.MustParse("00000000-0000-0000-0000-000000000011"): {
			Title: "AG! Calling",
			Type:  "Album",
			ArtistCredit: []mbz.MusicBrainzArtistCredit{
				{
					Artist: mbz.MusicBrainzArtist{
						Name: "ATARASHII GAKKO!",
						Aliases: []mbz.MusicBrainzArtistAlias{
							{
								Name:    "新しい学校のリーダーズ",
								Type:    "Artist name",
								Primary: true,
							},
						},
					},
					Name: "ATARASHII GAKKO!",
				},
			},
			Releases: []mbz.MusicBrainzRelease{
				{
					Title: "AG! Calling",
					ID:    "00000000-0000-0000-0000-000000000101",
					ArtistCredit: []mbz.MusicBrainzArtistCredit{
						{
							Artist: mbz.MusicBrainzArtist{
								Name: "ATARASHII GAKKO!",
								Aliases: []mbz.MusicBrainzArtistAlias{
									{
										Name:    "ATARASHII GAKKO!",
										Type:    "Artist name",
										Primary: true,
									},
								},
							},
							Name: "ATARASHII GAKKO!",
						},
					},
					Status: "Official",
				},
				{
					Title: "AG! Calling - Alt Title",
					ID:    "00000000-0000-0000-0000-000000000102",
					ArtistCredit: []mbz.MusicBrainzArtistCredit{
						{
							Artist: mbz.MusicBrainzArtist{
								Name: "ATARASHII GAKKO!",
								Aliases: []mbz.MusicBrainzArtistAlias{
									{
										Name:    "ATARASHII GAKKO!",
										Type:    "Artist name",
										Primary: true,
									},
								},
							},
							Name: "ATARASHII GAKKO!",
						},
					},
					Status: "Official",
				},
			},
		},
	}
	mbzReleaseData = map[uuid.UUID]*mbz.MusicBrainzRelease{
		uuid.MustParse("00000000-0000-0000-0000-000000000101"): {
			Title: "AG! Calling",
			ID:    "00000000-0000-0000-0000-000000000101",
			ArtistCredit: []mbz.MusicBrainzArtistCredit{
				{
					Artist: mbz.MusicBrainzArtist{
						Name: "ATARASHII GAKKO!",
						Aliases: []mbz.MusicBrainzArtistAlias{
							{
								Name:    "新しい学校のリーダーズ",
								Type:    "Artist name",
								Primary: true,
							},
						},
					},
					Name: "ATARASHII GAKKO!",
				},
			},
			Status: "Official",
		},
		uuid.MustParse("00000000-0000-0000-0000-000000000202"): {
			Title: "EVANGELION FINALLY",
			ID:    "00000000-0000-0000-0000-000000000202",
			ArtistCredit: []mbz.MusicBrainzArtistCredit{
				{
					Artist: mbz.MusicBrainzArtist{
						Name: "Various Artists",
					},
					Name: "Various Artists",
				},
			},
			Status: "Official",
		},
	}
	mbzTrackData = map[uuid.UUID]*mbz.MusicBrainzTrack{
		uuid.MustParse("00000000-0000-0000-0000-000000001001"): {
			Title:    "Tokyo Calling",
			LengthMs: 191000,
		},
	}
)

func getTestGetenv() func(string) string {
	dir, err := utils.GenerateRandomString(8)
	if err != nil {
		panic(err)
	}
	return func(env string) string {
		switch env {
		case cfg.ENABLE_STRUCTURED_LOGGING_ENV:
			return "true"
		case cfg.LOG_LEVEL_ENV:
			return "debug"
		case cfg.SQLITE_ENABLED:
			return "true"
		case cfg.CONFIG_DIR_ENV:
			return dir
		case cfg.DISABLE_DEEZER_ENV, cfg.DISABLE_COVER_ART_ARCHIVE_ENV, cfg.DISABLE_MUSICBRAINZ_ENV, cfg.ENABLE_FULL_IMAGE_CACHE_ENV:
			return "true"
		default:
			return ""
		}
	}
}

// func truncateTestData(t *testing.T) {
// 	err := store.Exec(
// 		`TRUNCATE
// 		artists,
// 		artist_aliases,
// 		tracks,
// 		artist_tracks,
// 		releases,
// 		artist_releases,
// 		release_aliases,
// 		listens
// 		RESTART IDENTITY CASCADE`)
// 	require.NoError(t, err)
// }

func setupTestDataWithMbzIDs(store *sqlite.Sqlite, t *testing.T) {
	err := store.Exec(
		`INSERT INTO artists (musicbrainz_id)
			VALUES ('00000000-0000-0000-0000-000000000001')`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO artist_aliases (artist_id, alias, source, is_primary)
			VALUES (1, 'ATARASHII GAKKO!', 'Testing', true)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO releases (musicbrainz_id)
			VALUES ('00000000-0000-0000-0000-000000000101')`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO release_aliases (release_id, alias, source, is_primary)
			VALUES (1, 'AG! Calling', 'Testing', true)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO artist_releases (artist_id, release_id)
			VALUES (1, 1)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO tracks (release_id, musicbrainz_id)
			VALUES (1, '00000000-0000-0000-0000-000000001001')`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO track_aliases (track_id, alias, source, is_primary)
			VALUES (1, 'Tokyo Calling', 'Testing', true)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO artist_tracks (artist_id, track_id)
			VALUES (1, 1)`)
	require.NoError(t, err)
}

func setupTestDataSansMbzIDs(store *sqlite.Sqlite, t *testing.T) {

	err := store.Exec(
		`INSERT INTO artists (musicbrainz_id)
			VALUES (NULL)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO artist_aliases (artist_id, alias, source, is_primary)
			VALUES (1, 'ATARASHII GAKKO!', 'Testing', true)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO releases (musicbrainz_id)
			VALUES (NULL)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO release_aliases (release_id, alias, source, is_primary)
			VALUES (1, 'AG! Calling', 'Testing', true)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO artist_releases (artist_id, release_id)
			VALUES (1, 1)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO tracks (release_id, musicbrainz_id)
			VALUES (1, NULL)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO track_aliases (track_id, alias, source, is_primary)
			VALUES (1, 'Tokyo Calling', 'Testing', true)`)
	require.NoError(t, err)
	err = store.Exec(
		`INSERT INTO artist_tracks (artist_id, track_id)
			VALUES (1, 1)`)
	require.NoError(t, err)
}

func newTestDB() *sqlite.Sqlite {
	s, err := sqlite.NewInMemory()
	if err != nil {
		panic(err)
	}

	// insert a user into the db with id 1 to use for tests
	err = s.Exec(`INSERT INTO users (username, password) VALUES ('test', 0x123)`)
	if err != nil {
		panic(err)
	}

	return s
}

func TestMain(m *testing.M) {
	// pool, err := dockertest.NewPool("")
	// if err != nil {
	// 	log.Fatalf("Could not construct pool: %s", err)
	// }

	// if err := pool.Client.Ping(); err != nil {
	// 	log.Fatalf("Could not connect to Docker: %s", err)
	// }

	// resource, err := pool.Run("postgres", "latest", []string{"POSTGRES_PASSWORD=secret"})
	// if err != nil {
	// 	log.Fatalf("Could not start resource: %s", err)
	// }

	err := cfg.Load(getTestGetenv(), "test")
	if err != nil {
		log.Fatalf("Could not load cfg: %s", err)
	}

	// if err := pool.Retry(func() error {
	// 	var err error
	// 	store, err = psql.New()
	// 	if err != nil {
	// 		log.Println("Failed to connect to test database, retrying...")
	// 		return err
	// 	}
	// 	return store.Ping(context.Background())
	// }); err != nil {
	// 	log.Fatalf("Could not connect to database: %s", err)
	// }

	// var err error
	// store, err = sqlite.NewInMemory()
	// if err != nil {
	// 	log.Fatal("Failed to create test sqlite DB")
	// }

	code := m.Run()

	// You can't defer this because os.Exit doesn't care for defer
	// if err := pool.Purge(resource); err != nil {
	// 	log.Fatalf("Could not purge resource: %s", err)
	// }

	err = os.RemoveAll(cfg.ConfigDir())
	if err != nil {
		log.Fatalf("Could not remove temporary config dir: %v", err)
	}

	os.Exit(code)
}

// From: https://brandur.org/fragments/go-equal-time
// EqualTime compares two times in a way that's safer and with better fail
// output than a call to `require.Equal` would produce.
//
// It takes care to:
//
//   - Strip off monotonic portions of timestamps so they aren't considered for
//     purposes of comparison.
//
//   - Truncate nanoseconds in a functionally equivalent way to how pgx would do
//     it so that times that have round-tripped from Postgres can still be
//     compared. Postgres only stores times to the microsecond level.
//
//   - Use formatted, human-friendly time outputs so that in case of a failure,
//     the discrepancy is easier to pick out.
func EqualTime(t testing.TB, t1, t2 time.Time) {
	// Note that leaving off the nanosecond portion will have the effect of
	// truncating it rather than rounding to the nearest microsecond, which
	// functionally matches pgx's behavior while persisting.
	const rfc3339Micro = "2006-01-02T15:04:05.999999Z07:00"

	require.Equal(t,
		t1.In(time.UTC).Format(rfc3339Micro),
		t2.In(time.UTC).Format(rfc3339Micro),
	)
}

func TestArtistStringParse(t *testing.T) {
	type input struct {
		Name  string
		Title string
	}
	cases := map[input][]string{
		// only one artist
		{"NELKE", ""}:                 {"NELKE"},
		{"The Brook & The Bluff", ""}: {"The Brook & The Bluff"},
		{"half·alive", ""}:            {"half·alive"},
		// Earth, Wind, & Fire
		{"Earth, Wind & Fire", "The Very Best of Earth, Wind & Fire"}: {"Earth, Wind & Fire"},
		// only artists in artist string
		{"Carly Rae Jepsen feat. Rufus Wainwright", ""}: {"Carly Rae Jepsen", "Rufus Wainwright"},
		{"Mimi (feat. HATSUNE MIKU & KAFU)", ""}:        {"Mimi", "HATSUNE MIKU", "KAFU"},
		{"Magnify Tokyo · Kanade Ishihara", ""}:         {"Magnify Tokyo", "Kanade Ishihara"},
		{"Daft Punk [feat. Paul Williams]", ""}:         {"Daft Punk", "Paul Williams"},
		// primary artist in artist string, features in title
		{"Tyler, The Creator", "CA (feat. Alice Smith, Leon Ware & Clem Creevy)"}: {"Tyler, The Creator", "Alice Smith", "Leon Ware", "Clem Creevy"},
		{"ONE OK ROCK", "C.U.R.I.O.S.I.T.Y. (feat. Paledusk and CHICO CARLITO)"}:  {"ONE OK ROCK", "Paledusk", "CHICO CARLITO"},
		{"Rat Tally", "In My Car feat. Madeline Kenney"}:                          {"Rat Tally", "Madeline Kenney"},
		// artists in both
		{"Daft Punk feat. Julian Casablancas", "Instant Crush (feat. Julian Casablancas)"}:   {"Daft Punk", "Julian Casablancas"},
		{"Paramore (feat. Joy Williams)", "Hate to See Your Heart Break feat. Joy Williams"}: {"Paramore", "Joy Williams"},
		{"MINSU", "오해 금지 (Feat. BIG Naughty)"}:                                               {"MINSU", "BIG Naughty"},
		{"MINSU", "오해 금지 [Feat. BIG Naughty]"}:                                               {"MINSU", "BIG Naughty"},
		{"MINSU", "오해 금지 Feat. BIG Naughty"}:                                                 {"MINSU", "BIG Naughty"},

		// custom separator
		{"MIMiNARI//楠木ともり", "眠れない"}: {"MIMiNARI", "楠木ともり"},

		// artist names containing "and" should not be split mid-word (#422)
		{"Avicii", "Without You (feat. Sandro Cavazza)"}:               {"Avicii", "Sandro Cavazza"},
		{"David Guetta", "When Love Takes Over (feat. Kelly Rowland)"}: {"David Guetta", "Kelly Rowland"},
		{"Main Artist", "Losing My Religion (feat. Pearl Andersson)"}:  {"Main Artist", "Pearl Andersson"},
		{"Main Artist", "Your Love (feat. Néha & Bertrand Lacoste)"}:   {"Main Artist", "Néha", "Bertrand Lacoste"},
		{"Main Artist [feat. Sandro Cavazza]", ""}:                     {"Main Artist", "Sandro Cavazza"},
		{"Main Artist feat. Kelly Rowland", ""}:                        {"Main Artist", "Kelly Rowland"},
		{"Main Artist", "Song (feat. Rowland, Brand, and Garland)"}:    {"Main Artist", "Rowland", "Brand", "Garland"},
		{"Main Artist", "Song (feat. Andersson, Andrew, and Anderson)"}: {
			"Main Artist", "Andersson", "Andrew", "Anderson",
		},
		{"Main Artist", "Song (feat. Sandro, Bertrand, Alexander, and Brandon)"}: {
			"Main Artist", "Sandro", "Bertrand", "Alexander", "Brandon",
		},
		{"Main Artist", "Song (feat. André, Fernández & Emeli Sandé)"}: {"Main Artist", "André", "Fernández", "Emeli Sandé"},
		{"Main Artist", "Song (feat. Anděl, Andé & Åand)"}:             {"Main Artist", "Anděl", "Andé", "Åand"},
		{"Main Artist", "Song (feat. Alice, Andersson)"}:               {"Main Artist", "Alice", "Andersson"},
		{"Main Artist", "Song (feat. Alice, Anděl)"}:                   {"Main Artist", "Alice", "Anděl"},
		{"Main Artist", "Song (feat. And-1 & And.Ypsilon)"}:            {"Main Artist", "And-1", "And.Ypsilon"},

		// real "and" conjunctions, case-insensitivity, Oxford commas, spacing, and edge boundaries
		{"Main Artist", "Song (feat. Alice and Bob)"}:             {"Main Artist", "Alice", "Bob"},
		{"Main Artist", "Song (feat. Alice, Bob, and Charlie)"}:   {"Main Artist", "Alice", "Bob", "Charlie"},
		{"Main Artist", "Song (feat. Alice & Bob and Charlie)"}:   {"Main Artist", "Alice", "Bob", "Charlie"},
		{"Main Artist", "Song (feat. Alice AND Bob)"}:             {"Main Artist", "Alice", "Bob"},
		{"Main Artist", "Song (feat. Alice And Bob)"}:             {"Main Artist", "Alice", "Bob"},
		{"Main Artist", "Song (feat. Alice   and   Bob)"}:         {"Main Artist", "Alice", "Bob"},
		{"Main Artist", "Song (feat. Alice,and Bob)"}:             {"Main Artist", "Alice", "Bob"},
		{"Main Artist", "Song (feat. Alice,  and  Bob)"}:          {"Main Artist", "Alice", "Bob"},
		{"Main Artist", "Song (feat. and Bob)"}:                   {"Main Artist", "Bob"},
		{"Main Artist", "Song (feat. Bob and)"}:                   {"Main Artist", "Bob"},
		{"Main Artist", "Song (feat. Alice, Bob, and)"}:           {"Main Artist", "Alice", "Bob"},
		{"Main Artist", "Song (feat. Alice and Bob and Charlie)"}: {"Main Artist", "Alice", "Bob", "Charlie"},
		{"Main Artist", "Song (feat. Rowland and Andersson)"}:     {"Main Artist", "Rowland", "Andersson"},
	}

	for in, out := range cases {
		artists := catalog.ParseArtists(in.Name, in.Title, []*regexp.Regexp{regexp.MustCompile(`\s*//\s*`), regexp.MustCompile(`\s+·\s+`)})
		assert.ElementsMatch(t, out, artists, "input: %+v", in)
	}
}
