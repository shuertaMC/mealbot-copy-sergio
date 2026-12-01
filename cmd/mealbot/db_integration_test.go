//go:build integration

// Postgres integration tests. They start a throwaway Postgres container with testcontainers-go, so they need
// Docker and are only compiled with the `integration` build tag:
//
//	go test -tags integration ./cmd/mealbot/
//
// Tests are skipped (not failed) when Docker is unavailable or when running with -short.
package main

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/johnamadeo/mealbot/internal/dbconn"
	"github.com/johnamadeo/mealbot/internal/jsonb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const postgresImage = "postgres:16-alpine"

var (
	containerOnce sync.Once
	containerURL  string
	containerErr  error
)

// startPostgres : Start one Postgres container shared by all integration tests in the package. It is reaped by
// testcontainers' Ryuk sidecar when the test process exits.
func startPostgres() (string, error) {
	ctx := context.Background()
	container, err := postgres.Run(ctx,
		postgresImage,
		postgres.WithDatabase("mealbot"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return "", err
	}
	return container.ConnectionString(ctx, "sslmode=disable")
}

// schemaStatements : schema.sql split into single statements, made runnable on an empty database.
//
// schema.sql starts with plain DROP TABLE statements (they fail on a fresh database, so IF EXISTS is added; this
// also makes the schema re-appliable between tests). It still declares members.pair_counts, a column the code
// has since renamed to last_round_with (see migration.go), so the same rename is applied here.
func schemaStatements(t *testing.T) []string {
	raw, err := os.ReadFile(filepath.Join("..", "..", "schema.sql"))
	require.NoError(t, err)

	sqlText := strings.ReplaceAll(string(raw), "DROP TABLE ", "DROP TABLE IF EXISTS ")
	sqlText = strings.ReplaceAll(sqlText, "pair_counts", "last_round_with")

	var statements []string
	for _, stmt := range strings.Split(sqlText, ";") {
		if strings.TrimSpace(stmt) != "" {
			statements = append(statements, stmt)
		}
	}
	return statements
}

// setupDB : Point the app at a freshly created schema in the shared Postgres container and return a handle for
// direct SQL.
func setupDB(t *testing.T) *sql.DB {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping Postgres integration test in -short mode")
	}
	testcontainers.SkipIfProviderIsNotHealthy(t)

	containerOnce.Do(func() {
		containerURL, containerErr = startPostgres()
	})
	require.NoError(t, containerErr)

	// All app code opens its connection through DBConnection(), which honors DATABASE_URL
	t.Setenv("DATABASE_URL", containerURL)

	db, err := dbconn.Open(DBConnection())
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	for _, stmt := range schemaStatements(t) {
		_, err := db.Exec(stmt)
		require.NoError(t, err, stmt)
	}
	return db
}

func writeCSV(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "members.csv")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestIntegrationOrganizations(t *testing.T) {
	setupDB(t)
	ctx := context.Background()

	orgs, err := getOrganizations(ctx, "admin@example.com")
	require.NoError(t, err)
	assert.Empty(t, orgs)

	require.NoError(t, createOrganization(ctx, "ysc", "admin@example.com"))
	require.NoError(t, createOrganization(ctx, "other", "admin@example.com"))
	require.NoError(t, createOrganization(ctx, "elsewhere", "someone@example.com"))

	orgs, err = getOrganizations(ctx, "admin@example.com")
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"ysc", "other"}, orgs)

	t.Run("duplicate key is detected", func(t *testing.T) {
		err := createOrganization(ctx, "ysc", "admin@example.com")
		require.Error(t, err)
		assert.True(t, dbconn.IsDuplicateKey(err))
		assert.Contains(t, err.Error(), DuplicateKeyErr)
	})

	t.Run("check constraint violation is not a duplicate key", func(t *testing.T) {
		err := createOrganization(ctx, "bad", "")
		require.Error(t, err)
		assert.False(t, dbconn.IsDuplicateKey(err))
	})

	t.Run("empty name is rejected before the database", func(t *testing.T) {
		assert.Error(t, createOrganization(ctx, "", "admin@example.com"))
	})

	t.Run("NULL cross match trait reads as empty string", func(t *testing.T) {
		trait, err := GetCrossMatchTrait(ctx, "ysc")
		require.NoError(t, err)
		assert.Equal(t, "", trait)

		require.NoError(t, setCrossMatchTrait(ctx, "ysc", "college"))
		trait, err = GetCrossMatchTrait(ctx, "ysc")
		require.NoError(t, err)
		assert.Equal(t, "college", trait)
	})

	t.Run("unknown organization has no trait", func(t *testing.T) {
		trait, err := GetCrossMatchTrait(ctx, "nope")
		require.NoError(t, err)
		assert.Equal(t, "", trait)
	})

	t.Run("orgs handler", func(t *testing.T) {
		rec := httptest.NewRecorder()
		GetOrganizationsHandler(rec, httptest.NewRequest(http.MethodGet, "/orgs?admin=someone@example.com", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{"orgs":["elsewhere"]}`, rec.Body.String())
	})
}

func TestIntegrationMembers(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	require.NoError(t, createOrganization(ctx, "ysc", "admin@example.com"))

	csvPath := writeCSV(t, "Name,Email,College,Year\n"+
		"Ann,ann@example.com,SM,2019\n"+
		"Bob,bob@example.com,BR,2020\n"+
		"Cy,cy@example.com,TD,2021\n")

	resp, err := createMembersFromCSV(ctx, "ysc", csvPath)
	require.NoError(t, err)
	require.Len(t, resp, 3)

	t.Run("members round-trip through JSONB columns", func(t *testing.T) {
		members, err := GetMembersFromDB(ctx, "ysc", true)
		require.NoError(t, err)
		require.Len(t, members, 3)

		// ORDER BY name
		assert.Equal(t, "Ann", members[0].Name)
		assert.Equal(t, "ann@example.com", members[0].Email)
		assert.Equal(t, map[string]string{"college": "SM", "year": "2019"}, members[0].Metadata)
		assert.Equal(t, map[string]int{"bob@example.com": -1, "cy@example.com": -1}, members[0].LastRoundWith)
		assert.Equal(t, "ysc", members[0].Organization)
	})

	t.Run("duplicate member key is detected", func(t *testing.T) {
		_, err := db.ExecContext(ctx,
			"INSERT INTO members (organization, email, name, metadata, last_round_with, active) VALUES ($1, $2, $3, $4, $5, $6)",
			"ysc", "ann@example.com", "Ann again", jsonb.JSONB(`{}`), jsonb.JSONB(`{}`), true)
		require.Error(t, err)
		assert.True(t, dbconn.IsDuplicateKey(err))
	})

	t.Run("foreign key violation is not a duplicate key", func(t *testing.T) {
		_, err := db.ExecContext(ctx,
			"INSERT INTO members (organization, email, name, metadata, last_round_with, active) VALUES ($1, $2, $3, $4, $5, $6)",
			"no-such-org", "x@example.com", "X", jsonb.JSONB(`{}`), jsonb.JSONB(`{}`), true)
		require.Error(t, err)
		assert.False(t, dbconn.IsDuplicateKey(err))
	})

	t.Run("NULL metadata is stored as SQL NULL and read back as a nil map", func(t *testing.T) {
		// A JSON null document is written as SQL NULL by jsonb.JSONB
		_, err := db.ExecContext(ctx,
			"INSERT INTO members (organization, email, name, metadata, last_round_with, active) VALUES ($1, $2, $3, $4, $5, $6)",
			"ysc", "dee@example.com", "Dee", jsonb.JSONB("null"), jsonb.JSONB(`{}`), true)
		require.NoError(t, err)

		var isNull bool
		require.NoError(t, db.QueryRowContext(ctx,
			"SELECT metadata IS NULL FROM members WHERE email = $1", "dee@example.com").Scan(&isNull))
		assert.True(t, isNull)

		members, err := GetMembersFromDB(ctx, "ysc", true)
		require.NoError(t, err)
		var dee *Member
		for i := range members {
			if members[i].Email == "dee@example.com" {
				dee = &members[i]
			}
		}
		require.NotNil(t, dee)
		assert.Nil(t, dee.Metadata)
		assert.Equal(t, map[string]int{}, dee.LastRoundWith)
	})

	t.Run("JSONB scans as bytes", func(t *testing.T) {
		var doc jsonb.JSONB
		require.NoError(t, db.QueryRowContext(ctx,
			"SELECT metadata FROM members WHERE email = $1", "bob@example.com").Scan(&doc))
		assert.JSONEq(t, `{"college":"BR","year":"2020"}`, string(doc))
	})

	t.Run("re-uploading deactivates removed members and updates the rest", func(t *testing.T) {
		csvPath := writeCSV(t, "Name,Email,College\n"+
			"Ann Renamed,ann@example.com,SM\n"+
			"Bob,bob@example.com,BR\n")
		_, err := createMembersFromCSV(ctx, "ysc", csvPath)
		require.NoError(t, err)

		active, err := GetMembersFromDB(ctx, "ysc", true)
		require.NoError(t, err)
		var names []string
		for _, m := range active {
			names = append(names, m.Name)
		}
		assert.Equal(t, []string{"Ann Renamed", "Bob"}, names)

		all, err := GetMembersFromDB(ctx, "ysc", false)
		require.NoError(t, err)
		assert.Len(t, all, 4, "deactivated members are kept in the database")

		var active2 bool
		require.NoError(t, db.QueryRowContext(ctx,
			"SELECT active FROM members WHERE email = $1", "cy@example.com").Scan(&active2))
		assert.False(t, active2)
	})

	t.Run("members of another organization are not returned", func(t *testing.T) {
		members, err := GetMembersFromDB(ctx, "other", false)
		require.NoError(t, err)
		assert.Empty(t, members)
	})

	t.Run("members handler", func(t *testing.T) {
		rec := httptest.NewRecorder()
		GetMembersHandler(rec, httptest.NewRequest(http.MethodGet, "/members?org=ysc", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "Ann Renamed")
	})
}

func TestIntegrationRounds(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	require.NoError(t, createOrganization(ctx, "ysc", "admin@example.com"))

	rounds, err := getRoundsFromDB(ctx, "ysc")
	require.NoError(t, err)
	assert.Empty(t, rounds)

	// MAX(id) is NULL for an organization without rounds; the first round gets id 0
	require.NoError(t, addRound(ctx, "ysc", "2019-01-01 10:55:00"))
	require.NoError(t, addRound(ctx, "ysc", "2019-01-02 10:55:00"))
	require.NoError(t, addRound(ctx, "ysc", "2019-01-03 10:55:00"))

	rounds, err = getRoundsFromDB(ctx, "ysc")
	require.NoError(t, err)
	require.Len(t, rounds, 3)
	for i, day := range []string{"2019-01-01", "2019-01-02", "2019-01-03"} {
		assert.True(t, strings.HasPrefix(rounds[i], day+" 10:55"), "round %d: %s", i, rounds[i])
	}

	t.Run("duplicate round id is detected", func(t *testing.T) {
		_, err := db.ExecContext(ctx,
			"INSERT INTO rounds (organization, id, scheduled_date, done) VALUES ($1, $2, $3, $4)",
			"ysc", 0, "2019-05-05 10:00:00", false)
		require.Error(t, err)
		assert.True(t, dbconn.IsDuplicateKey(err))
	})

	t.Run("negative round id violates the check constraint", func(t *testing.T) {
		_, err := db.ExecContext(ctx,
			"INSERT INTO rounds (organization, id, scheduled_date, done) VALUES ($1, $2, $3, $4)",
			"ysc", -1, "2019-05-05 10:00:00", false)
		require.Error(t, err)
		assert.False(t, dbconn.IsDuplicateKey(err))
	})

	t.Run("reschedule", func(t *testing.T) {
		require.NoError(t, rescheduleRound(ctx, "ysc", "2020-02-02 08:00:00", 1))
		rounds, err := getRoundsFromDB(ctx, "ysc")
		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(rounds[1], "2020-02-02 08:00"), rounds[1])
	})

	t.Run("removing a round renumbers the later ones", func(t *testing.T) {
		require.NoError(t, removeRound(ctx, "ysc", 0))

		rounds, err := getRoundsFromDB(ctx, "ysc")
		require.NoError(t, err)
		require.Len(t, rounds, 2)
		assert.True(t, strings.HasPrefix(rounds[0], "2020-02-02 08:00"), rounds[0])
		assert.True(t, strings.HasPrefix(rounds[1], "2019-01-03 10:55"), rounds[1])

		var maxID int
		require.NoError(t, db.QueryRowContext(ctx, "SELECT MAX(id) FROM rounds WHERE organization = $1", "ysc").Scan(&maxID))
		assert.Equal(t, 1, maxID)
	})

	t.Run("rounds handler", func(t *testing.T) {
		rec := httptest.NewRecorder()
		GetRoundsHandler(rec, httptest.NewRequest(http.MethodGet, "/rounds?org=ysc", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"rounds":[`)
	})
}

func TestIntegrationPairs(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	require.NoError(t, createOrganization(ctx, "ysc", "admin@example.com"))

	csvPath := writeCSV(t, "Name,Email\nAnn,ann@example.com\nBob,bob@example.com\nCy,cy@example.com\n")
	_, err := createMembersFromCSV(ctx, "ysc", csvPath)
	require.NoError(t, err)
	require.NoError(t, addRound(ctx, "ysc", "2019-01-01 10:55:00"))
	require.NoError(t, addRound(ctx, "ysc", "2019-01-08 10:55:00"))

	pairs, err := getPairsFromDB(ctx, "ysc")
	require.NoError(t, err)
	assert.Empty(t, pairs)

	members := MembersMap{
		"ann@example.com": {ID: "ann@example.com", LastRoundWith: map[string]int{"bob@example.com": 0, "cy@example.com": -1}},
		"bob@example.com": {ID: "bob@example.com", LastRoundWith: map[string]int{"ann@example.com": 0, "cy@example.com": -1}},
		"cy@example.com":  {ID: "cy@example.com", LastRoundWith: map[string]int{"ann@example.com": -1, "bob@example.com": -1}},
	}
	round := NewRound(0)
	round.AddPair("ann@example.com", "bob@example.com")
	require.NoError(t, saveRoundInDB(ctx, round, members, "ysc"))

	t.Run("saved pair is returned by round", func(t *testing.T) {
		pairs, err := getPairsFromDB(ctx, "ysc")
		require.NoError(t, err)
		require.Len(t, pairs, 1)
		require.Len(t, pairs[0], 1)
		assert.Equal(t, "ann@example.com", pairs[0][0].Member1.Email)
		assert.Equal(t, "Ann", pairs[0][0].Member1.Name)
		assert.Equal(t, "bob@example.com", pairs[0][0].Member2.Email)
		// extraId is part of the primary key, so it is stored as '' (never NULL) for a plain pair
		assert.Equal(t, "", pairs[0][0].ExtraMember.Email)
	})

	t.Run("round is marked done and last_round_with is persisted", func(t *testing.T) {
		var done bool
		require.NoError(t, db.QueryRowContext(ctx,
			"SELECT done FROM rounds WHERE organization = $1 AND id = $2", "ysc", 0).Scan(&done))
		assert.True(t, done)

		var notDone bool
		require.NoError(t, db.QueryRowContext(ctx,
			"SELECT done FROM rounds WHERE organization = $1 AND id = $2", "ysc", 1).Scan(&notDone))
		assert.False(t, notDone)

		stored, err := GetMembersFromDB(ctx, "ysc", true)
		require.NoError(t, err)
		require.Len(t, stored, 3)
		assert.Equal(t, 0, stored[0].LastRoundWith["bob@example.com"])
	})

	t.Run("saving the same pair twice is a duplicate key", func(t *testing.T) {
		err := saveRoundInDB(ctx, round, members, "ysc")
		require.Error(t, err)
		assert.True(t, dbconn.IsDuplicateKey(err))
	})

	t.Run("pair with a non-existent member violates the foreign key", func(t *testing.T) {
		bad := NewRound(1)
		bad.AddPair("ann@example.com", "ghost@example.com")
		err := saveRoundInDB(ctx, bad, members, "ysc")
		require.Error(t, err)
		assert.False(t, dbconn.IsDuplicateKey(err))
	})

	t.Run("pair with an extra member", func(t *testing.T) {
		_, err := db.ExecContext(ctx,
			"INSERT INTO pairs (organization, id1, id2, extraId, round) VALUES ($1, $2, $3, $4, $5)",
			"ysc", "ann@example.com", "bob@example.com", "cy@example.com", 1)
		require.NoError(t, err)

		pairs, err := getPairsFromDB(ctx, "ysc")
		require.NoError(t, err)
		require.Len(t, pairs, 2)
		assert.Equal(t, "cy@example.com", pairs[1][0].ExtraMember.Email)
	})

	t.Run("pairs handler", func(t *testing.T) {
		rec := httptest.NewRecorder()
		GetPairsHandler(rec, httptest.NewRequest(http.MethodGet, "/pairs?org=ysc", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"roundPairs"`)
	})
}

func TestIntegrationMigrateToLastRoundWith(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	require.NoError(t, createOrganization(ctx, "ysc", "admin@example.com"))
	require.NoError(t, createOrganization(ctx, "other", "admin@example.com"))

	_, err := createMembersFromCSV(ctx, "ysc", writeCSV(t, "Name,Email\nAnn,ann@example.com\nBob,bob@example.com\nCy,cy@example.com\nDee,dee@example.com\n"))
	require.NoError(t, err)
	_, err = createMembersFromCSV(ctx, "other", writeCSV(t, "Name,Email\nEve,eve@example.com\n"))
	require.NoError(t, err)

	// Dee is deactivated, so the migration must leave her stored data alone
	_, err = db.ExecContext(ctx, "UPDATE members SET active = false, last_round_with = $1 WHERE organization = $2 AND email = $3",
		`{"old@example.com": 7}`, "ysc", "dee@example.com")
	require.NoError(t, err)
	// Stale data on an active member must be rebuilt from the pairings
	_, err = db.ExecContext(ctx, "UPDATE members SET last_round_with = $1 WHERE organization = $2 AND email = $3",
		`{"stale@example.com": 5}`, "ysc", "ann@example.com")
	require.NoError(t, err)

	require.NoError(t, addRound(ctx, "ysc", "2019-01-01 10:55:00"))
	require.NoError(t, addRound(ctx, "ysc", "2019-01-08 10:55:00"))
	for _, p := range []struct {
		a, b  string
		round int
	}{
		{"ann@example.com", "bob@example.com", 0},
		{"ann@example.com", "cy@example.com", 1},
	} {
		_, err := db.ExecContext(ctx,
			"INSERT INTO pairs (organization, id1, id2, extraId, round) VALUES ($1, $2, $3, $4, $5)",
			"ysc", p.a, p.b, "", p.round)
		require.NoError(t, err)
	}

	require.NoError(t, migrateToLastRoundWithForPairing())

	lastRoundWith := func(org string) map[string]map[string]int {
		members, err := GetMembersFromDB(ctx, org, false)
		require.NoError(t, err)
		out := map[string]map[string]int{}
		for _, m := range members {
			out[m.Email] = m.LastRoundWith
		}
		return out
	}

	ysc := lastRoundWith("ysc")
	assert.Equal(t, map[string]int{"bob@example.com": 0, "cy@example.com": 1}, ysc["ann@example.com"])
	assert.Equal(t, map[string]int{"ann@example.com": 0}, ysc["bob@example.com"])
	assert.Equal(t, map[string]int{"ann@example.com": 1}, ysc["cy@example.com"])
	assert.Equal(t, map[string]int{"old@example.com": 7}, ysc["dee@example.com"])
	assert.Empty(t, lastRoundWith("other")["eve@example.com"])
}
