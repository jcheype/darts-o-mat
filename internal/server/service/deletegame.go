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
// participant is the viewer's own player, one of its guests or a bot, so nobody else's
// games and statistics change. A deleted player belongs to nobody, so a game with one
// can't be deleted.
func (v GameView) MayDelete() bool {
	if !v.Finished() || v.Game.TournamentID != nil {
		return false
	}
	for _, p := range v.Game.Participants {
		if !v.IsMine(p.PlayerID) && !v.Game.IsBot(p.PlayerID) {
			return false
		}
	}
	return true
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
