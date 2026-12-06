package apikey

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test_Middleware_AllocBudget pins the per-request allocation count of the API-key check. The
// canonical header key lets Header.Get answer without allocating, so a valid key costs nothing.
func Test_Middleware_AllocBudget(t *testing.T) {
	if raceEnabled {
		t.Skip(
			"the race detector allocates on almost every access; run without -race to measure the budget",
		)
	}

	handler := Middleware("key1")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("x-api-key", "key1")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req) // warm lazily initialized state

	allocs := testing.AllocsPerRun(200, func() {
		handler.ServeHTTP(w, req)
	})

	assert.Zero(t, allocs, "a valid API key must not allocate on the hot path")
}
