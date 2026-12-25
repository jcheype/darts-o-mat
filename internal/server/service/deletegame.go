package service

import (
	"context"
	"fmt"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
)

// ErrNotDeletable means the viewer may not delete the game, see GameView.MayDelete.
var ErrNotDeletable = fmt.Errorf("%w: the game can't be deleted", ErrForbidden)

// MayDelete reports whether the viewer may delete the game (DeleteGame), the one place of
// the rule: nothing is running anymore (it is over or was aborted, so a game in the lobby
// or a running one is left first), it isn't a match of a tournament, and every
// participant is the viewer's own player, one of its guests, a bot or a deleted player
// (a guest deleted since, or an account that is gone: nobody sees their statistics
// anymore), so no other account's games and statistics change.
func (v GameView) MayDelete() bool {
	if !v.Finished() || v.Game.TournamentID != nil {
		return false
	}
	for _, p := range v.Game.Participants {
		if !v.IsMine(p.PlayerID) && !v.Game.IsBot(p.PlayerID) && !v.isDeletedPlayer(p.PlayerID) {
			return false
		}
	}
	return true
}

// isDeletedPlayer reports whether a player of the game was deleted (player.Player.Deleted).
func (v GameView) isDeletedPlayer(playerID int64) bool {
	for _, p := range v.Players {
		if p.ID == playerID {
			return p.Deleted()
		}
	}
	return false
}

// DeleteGame deletes a game of the account with its darts, results and everything else
// that belongs to it, so it is gone from the statistics, too. It answers ErrNotFound for
// an account that takes no part in the game and ErrNotDeletable if the game may not be
// deleted (GameView.MayDelete).
func (s *Service) DeleteGame(ctx context.Context, acc account.Account, id int64) error {
	unlock, err := s.lock(ctx, "DeleteGame")
	if err != nil {
		return err
	}
	defer unlock()
	return s.deleteGame(ctx, acc, id)
}

// AbortedGames are the aborted games of the account that it may delete (GameView.MayDelete):
// the start page doesn't list them, but their darts still count in the heatmap.
func (s *Service) AbortedGames(ctx context.Context, acc account.Account) ([]GameView, error) {
	games, err := s.store.ListAbortedGames(ctx, acc.ID, acc.PlayerID)
	if err != nil {
		return nil, err
	}
	views, err := s.views(ctx, acc, games)
	if err != nil {
		return nil, err
	}
	deletable := views[:0]
	for _, v := range views {
		if v.MayDelete() {
			deletable = append(deletable, v)
		}
	}
	return deletable, nil
}

// DeleteAbortedGames deletes all aborted games the account may delete (AbortedGames), each
// like DeleteGame, and returns how many.
func (s *Service) DeleteAbortedGames(ctx context.Context, acc account.Account) (int, error) {
	unlock, err := s.lock(ctx, "DeleteAbortedGames")
	if err != nil {
		return 0, err
	}
	defer unlock()
	views, err := s.AbortedGames(ctx, acc)
	if err != nil {
		return 0, err
	}
	for i, v := range views {
		if err := s.deleteGame(ctx, acc, v.Game.ID); err != nil {
			return i, err
		}
	}
	return len(views), nil
}

// deleteGame is DeleteGame for a caller that holds the lock.
func (s *Service) deleteGame(ctx context.Context, acc account.Account, id int64) error {
	v, err := s.loadView(ctx, acc, id)
	if err != nil {
		return err
	}
	if !v.MayDelete() {
		return ErrNotDeletable
	}
	if err := s.store.DeleteGame(ctx, id); err != nil {
		return err
	}
	// The game it was the rematch of may be rematched again: its page changes.
	if v.Game.RematchOf != nil {
		s.publish(key(gameKey, *v.Game.RematchOf))
	}
	return nil
}
