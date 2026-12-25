package controller

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

// startedGame leaves the site's lobby, then creates and starts a game of one dart (40 with a
// double 20) and returns its ID; finish throws that dart.
func (s *botSite) startedGame(t *testing.T) int64 {
	t.Helper()
	ctx := context.Background()
	if _, err := s.svc.LeaveGame(ctx, s.acc, s.gameID); err != nil { // her player takes part in one game at a time
		t.Fatal(err)
	}
	g := game.Game{Settings: game.Settings{Mode: game.ModeX01, Rules: &x01.Settings{StartScore: 40, OutMode: x01.OutModeSingle}}}
	v, err := s.svc.CreateGame(ctx, s.acc, g, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.gameID = v.Game.ID
	if err := s.svc.Start(ctx, s.acc, service.GameLobby(v.Game.ID)); err != nil {
		t.Fatal(err)
	}
	return v.Game.ID
}

func (s *botSite) finish(t *testing.T) {
	t.Helper()
	if _, err := s.svc.AddDart(context.Background(), s.acc, s.gameID, throw.Dart{Number: 20, Segment: dartboard.Double}); err != nil {
		t.Fatal(err)
	}
}

// The start page offers the ✕ for a game that is over only, and the request deletes it and
// answers with the list again; a game that is running stays, and so does what it lists.
func TestDeleteGameFromRecentGames(t *testing.T) {
	t.Parallel()
	s := newBotSite(t)
	id := s.startedGame(t)
	link := `href="/games/` + strconv.FormatInt(id, 10) + `"`
	del := `hx-post="/games/` + strconv.FormatInt(id, 10) + `/delete"`

	home := s.do(http.MethodGet, "/", nil).Body.String()
	if !strings.Contains(home, link) || strings.Contains(home, del) {
		t.Fatalf("running game on the start page: listed %v, with ✕ %v; want listed, no ✕", strings.Contains(home, link), strings.Contains(home, del))
	}
	if w := s.do(http.MethodPost, "/games/"+strconv.FormatInt(id, 10)+"/delete", nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), link) {
		t.Errorf("delete a running game: %d, listed again %v; want 200 with the game still in the list", w.Code, strings.Contains(w.Body.String(), link))
	}
	if _, err := s.svc.Game(t.Context(), s.acc, id); err != nil {
		t.Fatalf("the running game was deleted: %v", err)
	}

	s.finish(t)
	home = s.do(http.MethodGet, "/", nil).Body.String()
	confirm := `hx-confirm="Delete this game for good?`
	if !strings.Contains(home, del) || !strings.Contains(home, confirm) {
		t.Fatalf("finished game on the start page: ✕ %v, confirmation %v; want both", strings.Contains(home, del), strings.Contains(home, confirm))
	}
	w := s.do(http.MethodPost, "/games/"+strconv.FormatInt(id, 10)+"/delete", nil)
	if body := w.Body.String(); w.Code != http.StatusOK || !strings.Contains(body, `id="recent-games"`) || strings.Contains(body, link) {
		t.Errorf("delete a finished game: %d %s; want 200 with the list without it", w.Code, body)
	}
	if _, err := s.svc.Game(t.Context(), s.acc, id); err == nil {
		t.Error("the finished game is still there")
	}
	if w := s.do(http.MethodPost, "/games/"+strconv.FormatInt(id, 10)+"/delete", nil); w.Code != http.StatusNotFound {
		t.Errorf("delete it again: %d, want 404", w.Code)
	}
}

// A game that was aborted isn't in the list.
func TestAbortedGameIsNotOnTheStartPage(t *testing.T) {
	t.Parallel()
	s := newBotSite(t)
	id := s.startedGame(t)
	link := `href="/games/` + strconv.FormatInt(id, 10) + `"`
	if home := s.do(http.MethodGet, "/", nil).Body.String(); !strings.Contains(home, link) {
		t.Fatal("the running game isn't on the start page")
	}
	if _, err := s.svc.LeaveGame(t.Context(), s.acc, id); err != nil { // her only player: aborts it
		t.Fatal(err)
	}
	if home := s.do(http.MethodGet, "/", nil).Body.String(); strings.Contains(home, link) {
		t.Error("the aborted game is on the start page")
	}
}
