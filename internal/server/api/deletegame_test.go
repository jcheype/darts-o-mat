package api

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/service"
	"github.com/sj14/darts-o-mat/internal/server/store"
	"golang.org/x/crypto/bcrypt"
)

// DELETE /games/{id} deletes a game that is over; one that is running is forbidden, one of
// someone else's isn't found.
func TestDeleteGameAPI(t *testing.T) {
	t.Parallel()
	st, err := store.NewSQLite(context.Background(), "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() }) // the in-memory database is gone with it, also for -count
	h := New(service.New(st, service.Options{PasswordCost: bcrypt.MinCost})).Routes()
	anna, ben := newClient(t, h, "anna"), newClient(t, h, "ben")

	created := anna.expect(http.StatusCreated, "POST", "/games", `{"mode":"x01","rules":{"start_score":40,"out_mode":"single"}}`)
	path := "/games/" + strconv.FormatInt(int64(created["game"].(map[string]any)["id"].(float64)), 10)
	anna.expect(http.StatusOK, "POST", path+"/start", ``)

	anna.expect(http.StatusForbidden, "DELETE", path, ``)
	anna.expect(http.StatusCreated, "POST", path+"/darts", `{"number":20,"segment":"double"}`)
	ben.expect(http.StatusNotFound, "DELETE", path, ``)
	anna.expect(http.StatusNoContent, "DELETE", path, ``)
	anna.expect(http.StatusNotFound, "GET", path, ``)
	anna.expect(http.StatusNotFound, "DELETE", path, ``)
}
