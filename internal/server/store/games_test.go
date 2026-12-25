package store

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/store/storetest"
	"github.com/skudra-go/ant"
)

// Of the games on a board only those that may still be running are listed: started, not
// aborted, not completed. Games on other boards aren't.
func TestListUnfinishedGamesByBoard(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := NewSQLite(ctx, "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() }) // the in-memory database is gone with it, also for -count
	b, other := board.Board{AccountID: 1, Name: "B"}, board.Board{AccountID: 1, Name: "Other"}
	for _, x := range []*board.Board{&b, &other} {
		if err := st.CreateBoard(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	create := func(boardID int64, change func(g *game.Game) error) int64 {
		g := game.Game{
			Settings:     game.Settings{Mode: game.ModeX01, Legs: 1, Sets: 1, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}},
			Participants: []game.Participant{{PlayerID: 1, BoardID: &boardID}},
		}
		if err := st.CreateGame(ctx, &g); err != nil {
			t.Fatal(err)
		}
		if change != nil {
			if err := change(&g); err != nil {
				t.Fatal(err)
			}
		}
		return g.ID
	}
	start := func(g *game.Game) error { g.StartedAt = &now; return st.StartGame(ctx, g) }

	running := create(b.ID, start)
	create(b.ID, nil) // in the lobby
	create(b.ID, func(g *game.Game) error {
		if err := start(g); err != nil {
			return err
		}
		g.AbortedAt = &now
		return st.AbortGame(ctx, g)
	})
	create(b.ID, func(g *game.Game) error {
		if err := start(g); err != nil {
			return err
		}
		g.CompletedAt = &now
		return st.CompleteGame(ctx, g)
	})
	create(other.ID, start)

	games, err := st.ListUnfinishedGamesByBoard(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 1 || games[0].ID != running {
		t.Errorf("listed %d games, want only the running one (%d): %+v", len(games), running, games)
	}
}

// ListRecentGames leaves out the aborted games; ListGames lists them.
func TestListRecentGamesLeavesOutAborted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := NewSQLite(ctx, "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() }) // the in-memory database is gone with it, also for -count
	anna := createAccount(t, st, "anna")
	now := time.Now()
	var ids []int64
	for range 3 {
		ids = append(ids, createX01Game(t, st, anna.PlayerID).ID)
	}
	aborted := game.Game{ID: ids[1], AbortedAt: &now}
	if err := st.AbortGame(ctx, &aborted); err != nil {
		t.Fatal(err)
	}

	recent, err := st.ListRecentGames(ctx, anna.ID, anna.PlayerID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 2 || recent[0].ID != ids[2] || recent[1].ID != ids[0] {
		t.Errorf("recent games = %+v, want %d and %d, newest first, the limit counting without the aborted one", recent, ids[2], ids[0])
	}
	all, err := st.ListGames(ctx, anna.ID, anna.PlayerID, 0)
	if err != nil || len(all) != 3 {
		t.Errorf("all games: %d, %v; want 3", len(all), err)
	}
}

func createX01Game(t *testing.T, st *Store, playerIDs ...int64) game.Game {
	t.Helper()
	return createRematch(t, st, nil, playerIDs...)
}

// createRematch creates a game that is the rematch of the game, if there is one.
func createRematch(t *testing.T, st *Store, of *int64, playerIDs ...int64) game.Game {
	t.Helper()
	g := game.Game{RematchOf: of, Settings: game.Settings{Mode: game.ModeX01, Legs: 1, Sets: 1, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}}}
	for _, id := range playerIDs {
		g.Participants = append(g.Participants, game.Participant{PlayerID: id, Status: game.InvitationAccepted})
	}
	if err := st.CreateGame(t.Context(), &g); err != nil {
		t.Fatal(err)
	}
	return g
}

// Deleting a game removes what belongs only to it and leaves the other games alone: their
// darts, participants, results, thumbs and games left, and the game that was its rematch only
// loses its pointer to it.
func TestDeleteGame(t *testing.T) {
	t.Parallel()
	st, err := NewSQLite(t.Context(), "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() }) // the in-memory database is gone with it, also for -count
	testDeleteGame(t, st)
	if os.Getenv(storetest.PostgresEnv) != "" {
		testDeleteGame(t, newPostgresDatabase(t, "darts_o_mat_delete_game"))
	}
}

func testDeleteGame(t *testing.T, st *Store) {
	t.Helper()
	ctx := t.Context()
	doomed, kept := createX01Game(t, st, 1, 2), createX01Game(t, st, 1, 2)
	rematch := createRematch(t, st, &doomed.ID, 1, 2) // points at the game that goes
	for _, g := range []game.Game{doomed, kept} {
		if err := st.AddDart(ctx, &throw.Dart{GameID: g.ID, PlayerID: 1, Number: 20, Segment: dartboard.Triple}); err != nil {
			t.Fatal(err)
		}
		if err := st.AddResults(ctx, []stats.Result{{GameID: g.ID, PlayerID: 1, Mode: game.ModeX01}, {GameID: g.ID, PlayerID: 2, Mode: game.ModeX01}}); err != nil {
			t.Fatal(err)
		}
		if err := st.SetRating(ctx, player.Rating{GameID: g.ID, RaterID: 1, RatedID: 2, Up: true}); err != nil {
			t.Fatal(err)
		}
		if err := st.AddQuits(ctx, []stats.Quit{{PlayerID: 2, TargetID: g.ID, Mode: game.ModeX01}}); err != nil {
			t.Fatal(err)
		}
	}
	// A tournament's quit with the same number as the doomed game's id stays.
	if err := st.AddQuits(ctx, []stats.Quit{{PlayerID: 2, Tournament: true, TargetID: doomed.ID, Mode: game.ModeX01}}); err != nil {
		t.Fatal(err)
	}

	if err := st.DeleteGame(ctx, doomed.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetGame(ctx, doomed.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the deleted game: got %v, want ErrNotFound", err)
	}
	if err := st.DeleteGame(ctx, doomed.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting it again: got %v, want ErrNotFound", err)
	}
	if darts, _ := st.ListDarts(ctx, doomed.ID); len(darts) != 0 {
		t.Errorf("%d darts of the deleted game left", len(darts))
	}
	if n, _ := databaseOf(st).GamePlayers.Where(ant.Eq(&gamePlayerCols.GameID, doomed.ID)).Count(ctx); n != 0 {
		t.Errorf("%d participants of the deleted game left", n)
	}
	if got, _ := st.ListRatingsBy(ctx, doomed.ID, 1); len(got) != 0 {
		t.Errorf("%d thumbs of the deleted game left", len(got))
	}
	results, _ := st.ListResults(ctx, []int64{1, 2})
	if len(results) != 2 || results[0].GameID != kept.ID || results[1].GameID != kept.ID {
		t.Errorf("results after deleting = %+v, want only those of the other game", results)
	}
	quits, _ := st.ListQuits(ctx, []int64{2})
	if len(quits) != 2 {
		t.Errorf("quits after deleting = %+v, want the other game's and the tournament's", quits)
	}
	for _, q := range quits {
		if !q.Tournament && q.TargetID != kept.ID {
			t.Errorf("a quit of the deleted game is left: %+v", q)
		}
	}

	// The other games are as they were.
	if g, err := st.GetGame(ctx, kept.ID); err != nil || len(g.Participants) != 2 {
		t.Errorf("the other game: %d participants, %v", len(g.Participants), err)
	}
	if darts, _ := st.ListDarts(ctx, kept.ID); len(darts) != 1 {
		t.Errorf("the other game has %d darts, want 1", len(darts))
	}
	if got, _ := st.ListRatingsBy(ctx, kept.ID, 1); len(got) != 1 {
		t.Errorf("the other game has %d thumbs, want 1", len(got))
	}
	if g, err := st.GetGame(ctx, rematch.ID); err != nil || g.RematchOf != nil {
		t.Errorf("the rematch: of %v, %v; want it without a pointer to the deleted game", g.RematchOf, err)
	}
	// Each game had its own settings row, and the deleted game's is gone.
	if n, _ := databaseOf(st).X01.Count(ctx); n != 2 {
		t.Errorf("%d settings rows left, want the 2 of the other games", n)
	}
}
