package service

import (
	"context"
	"errors"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
)

// An account deletes a game that is over with its guests and bots; the game, its darts and
// its results are gone then, also from the statistics.
func TestDeleteGame(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newBotService(t)
	anna := register(t, s, "anna")
	guest, err := s.CreateGuest(ctx, anna, "Gast")
	if err != nil {
		t.Fatal(err)
	}

	own, err := createGame(ctx, s, anna, quick(anna.PlayerID, guest.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDart(ctx, anna, own.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	// The next game completes the first, so its results are stored.
	botGameID := lobbyWithBots(t, s, anna, quick(anna.PlayerID), 20000)
	if err := s.Start(ctx, anna, GameLobby(botGameID)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDart(ctx, anna, botGameID, d20); err != nil {
		t.Fatal(err)
	}
	if sum, err := s.Stats(ctx, anna, stats.Filter{}); err != nil || sum[0].X01.Games != 1 {
		t.Fatalf("statistics before deleting: %+v, %v; want the finished game with the guest", sum[0].X01, err)
	}

	if v, err := s.Game(ctx, anna, own.Game.ID); err != nil || !v.MayDelete() {
		t.Fatalf("a finished game of her own and a guest: may delete %v, %v; want true", v.MayDelete(), err)
	}
	if err := s.DeleteGame(ctx, anna, own.Game.ID); err != nil {
		t.Fatalf("delete a finished game: %v", err)
	}
	if _, err := s.Game(ctx, anna, own.Game.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the deleted game: got %v, want ErrNotFound", err)
	}
	if darts, _ := s.store.ListDarts(ctx, own.Game.ID); len(darts) != 0 {
		t.Errorf("the deleted game's darts: %d left", len(darts))
	}
	if sum, err := s.Stats(ctx, anna, stats.Filter{}); err != nil || sum[0].X01.Games != 0 || sum[1].X01.Games != 0 {
		t.Errorf("statistics after deleting: %+v, %v; want no games", sum, err)
	}

	// The game with the bot is over, too: its bot is no other account's player.
	if v, err := s.Game(ctx, anna, botGameID); err != nil || !v.Game.HasBots() || !v.MayDelete() {
		t.Fatalf("a finished game against a bot: may delete %v, %v; want true", v.MayDelete(), err)
	}
	if err := s.DeleteGame(ctx, anna, botGameID); err != nil {
		t.Errorf("delete a finished game against a bot: %v", err)
	}
}

// Only a game nothing happens in anymore, of the account's own players, can be deleted.
func TestDeleteGameRefused(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, cara := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "cara")
	befriend(t, s, anna, ben)
	guests := make([]int64, 4)
	for i := range guests {
		g, err := s.CreateGuest(ctx, anna, "Gast "+string(rune('A'+i)))
		if err != nil {
			t.Fatal(err)
		}
		guests[i] = g.ID
	}
	// A game in the lobby, then the same started: it runs.
	lobby, err := s.CreateGame(ctx, anna, quick(anna.PlayerID), 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteGame(ctx, anna, lobby.Game.ID); !errors.Is(err, ErrNotDeletable) || !errors.Is(err, ErrForbidden) {
		t.Errorf("delete a game in the lobby: got %v, want ErrNotDeletable (forbidden)", err)
	}
	if v, _ := s.Game(ctx, anna, lobby.Game.ID); v.MayDelete() {
		t.Error("a game in the lobby may be deleted")
	}
	if err := s.Start(ctx, anna, GameLobby(lobby.Game.ID)); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteGame(ctx, anna, lobby.Game.ID); !errors.Is(err, ErrNotDeletable) {
		t.Errorf("delete a running game: got %v, want ErrNotDeletable", err)
	}
	if v, _ := s.Game(ctx, anna, lobby.Game.ID); v.MayDelete() {
		t.Error("a running game may be deleted")
	}
	if _, err := s.LeaveGame(ctx, anna, lobby.Game.ID); err != nil { // her own player is free again
		t.Fatal(err)
	}

	// A finished game with ben's player: neither of them may delete it.
	withBen, err := createGame(ctx, s, anna, quick(anna.PlayerID), []string{"ben"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acceptGame(ctx, s, ben, withBen.Game.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDart(ctx, anna, withBen.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteGame(ctx, anna, withBen.Game.ID); !errors.Is(err, ErrNotDeletable) {
		t.Errorf("anna deletes a game with ben's player: got %v, want ErrNotDeletable", err)
	}
	if err := s.DeleteGame(ctx, ben, withBen.Game.ID); !errors.Is(err, ErrNotDeletable) {
		t.Errorf("ben deletes a game with anna's player: got %v, want ErrNotDeletable", err)
	}
	if err := s.DeleteGame(ctx, cara, withBen.Game.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("cara deletes a game she takes no part in: got %v, want ErrNotFound", err)
	}
	if _, err := s.Game(ctx, anna, withBen.Game.ID); err != nil {
		t.Errorf("the refused game is gone: %v", err)
	}

	// A game of a tournament, finished.
	tv, err := createTournament(ctx, s, anna, quickTournament(tournament.RoundRobin, anna.PlayerID, guests[1], guests[2]), nil)
	if err != nil {
		t.Fatal(err)
	}
	match, err := s.StartMatch(ctx, anna, tv.Tournament.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDart(ctx, anna, match.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.Game(ctx, anna, match.Game.ID); !v.Common().GameOver || v.MayDelete() {
		t.Errorf("a finished game of a tournament: over %v, may delete %v; want over, false", v.Common().GameOver, v.MayDelete())
	}
	if err := s.DeleteGame(ctx, anna, match.Game.ID); !errors.Is(err, ErrNotDeletable) {
		t.Errorf("delete a tournament's game: got %v, want ErrNotDeletable", err)
	}
}

// A game that was aborted can be deleted, and the start page doesn't list it.
func TestAbortedGameIsNotRecentAndCanBeDeleted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	guest, err := s.CreateGuest(ctx, anna, "Gast")
	if err != nil {
		t.Fatal(err)
	}
	aborted, err := createGame(ctx, s, anna, x01Game(anna.PlayerID, guest.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.LeaveGame(ctx, anna, aborted.Game.ID); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.Game(ctx, anna, aborted.Game.ID); !v.Game.Aborted() || !v.MayDelete() {
		t.Fatalf("after leaving: aborted %v, may delete %v; want both", v.Game.Aborted(), v.MayDelete())
	}
	running, err := createGame(ctx, s, anna, x01Game(anna.PlayerID, guest.ID), nil)
	if err != nil {
		t.Fatal(err)
	}

	games := func(list func(context.Context, int) ([]GameView, error)) []int64 {
		views, err := list(ctx, 10)
		if err != nil {
			t.Fatal(err)
		}
		ids := []int64{}
		for _, v := range views {
			ids = append(ids, v.Game.ID)
		}
		return ids
	}
	recent := games(func(ctx context.Context, n int) ([]GameView, error) { return s.ListRecentGames(ctx, anna, n) })
	if len(recent) != 1 || recent[0] != running.Game.ID {
		t.Errorf("recent games = %v, want only the running one (%d)", recent, running.Game.ID)
	}
	all := games(func(ctx context.Context, n int) ([]GameView, error) { return s.ListGames(ctx, anna, n) })
	if len(all) != 2 {
		t.Errorf("all games = %v, want both", all)
	}
	if err := s.DeleteGame(ctx, anna, aborted.Game.ID); err != nil {
		t.Errorf("delete an aborted game: %v", err)
	}
	if _, err := s.Game(ctx, anna, aborted.Game.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the deleted game: got %v, want ErrNotFound", err)
	}
}

// A game with a guest deleted since can still be deleted: that player belongs to nobody.
func TestDeleteGameWithDeletedGuest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newBotService(t)
	anna := register(t, s, "anna")
	guest, err := s.CreateGuest(ctx, anna, "Gast")
	if err != nil {
		t.Fatal(err)
	}
	g, err := createGame(ctx, s, anna, quick(anna.PlayerID, guest.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDart(ctx, anna, g.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteGuest(ctx, anna, guest.ID); err != nil {
		t.Fatal(err)
	}
	if v, err := s.Game(ctx, anna, g.Game.ID); err != nil || !v.MayDelete() {
		t.Fatalf("a finished game with a deleted guest: may delete %v, %v; want true", v.MayDelete(), err)
	}
	if err := s.DeleteGame(ctx, anna, g.Game.ID); err != nil {
		t.Errorf("delete a finished game with a deleted guest: %v", err)
	}
}

// The aborted games the account may delete are counted for the start page's button and
// deleted all at once; a running game stays.
func TestDeleteAbortedGames(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	guest, err := s.CreateGuest(ctx, anna, "Gast")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		g, err := createGame(ctx, s, anna, x01Game(anna.PlayerID, guest.ID), nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.LeaveGame(ctx, anna, g.Game.ID); err != nil {
			t.Fatal(err)
		}
	}
	running, err := createGame(ctx, s, anna, x01Game(anna.PlayerID, guest.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	if aborted, err := s.AbortedGames(ctx, anna); err != nil || len(aborted) != 2 {
		t.Fatalf("aborted games = %d, %v; want 2", len(aborted), err)
	}
	if n, err := s.DeleteAbortedGames(ctx, anna); err != nil || n != 2 {
		t.Fatalf("delete aborted games = %d, %v; want 2", n, err)
	}
	if aborted, _ := s.AbortedGames(ctx, anna); len(aborted) != 0 {
		t.Errorf("aborted games after deleting = %d, want 0", len(aborted))
	}
	if _, err := s.Game(ctx, anna, running.Game.ID); err != nil {
		t.Errorf("the running game: %v", err)
	}
}
