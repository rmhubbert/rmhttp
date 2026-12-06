package headers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test_Middleware_AllocBudget pins the per-request allocation count of the headers middleware.
// Header.Set always allocates the value slice, so one allocation per configured header is expected;
// canonicalising keys at construction must not add a second allocation for the key.
func Test_Middleware_AllocBudget(t *testing.T) {
	if raceEnabled {
		t.Skip(
			"the race detector allocates on almost every access; run without -race to measure the budget",
		)
	}

	handler := Middleware(map[string]string{"x-custom-header": "value"})(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
	)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req) // warm lazily initialized state

	allocs := testing.AllocsPerRun(200, func() {
		handler.ServeHTTP(w, req)
	})

	assert.LessOrEqual(t, allocs, 1.0, "a lowercase header key must not allocate twice per request")
}
