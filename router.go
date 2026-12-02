package rmhttp

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
)

// ------------------------------------------------------------------------------------------------
// ROUTER
// ------------------------------------------------------------------------------------------------

// The Router loads Routes into the underlying HTTP request multiplexer, as well as handling each
// request, ensuring that ResponseWriter and Request objects are properly configured. The Router
// also manages custom error handlers to ensure that the HTTP Error Handler can operate
// properly.
type Router struct {
	Mux *http.ServeMux

	// errorMu serializes AddErrorHandler writes; serving reads the immutable snapshot held in
	// errorHandlers, so the hot lookup is a single atomic load plus a map index — no locking,
	// no type assertion. Writes clone-on-store: registration is complete before the server
	// starts in normal use, and stays safe for the concurrent edge.
	errorMu       sync.Mutex
	errorHandlers atomic.Pointer[map[int]http.Handler]

	// routeMu serializes Handle writes; serving reads the immutable snapshot held in routes, so
	// the hot lookup is a single atomic load plus a map index — no locking. Writes clone-on-store,
	// matching errorHandlers above, so route registration stays safe for concurrent use (as the
	// package doc promises) even if it races with serving.
	routeMu sync.Mutex
	routes  atomic.Pointer[map[string]registeredRoute]
}

// registeredRoute records what Router.Handle registered for one pattern.
type registeredRoute struct {
	handler http.Handler
	params  []routeParam

	// nativeMatch marks patterns where ServeHTTP should let the mux perform the (second) match
	// itself rather than re-derive path values with SetPathValue. For one or two plain
	// wildcards the mux's own match is cheaper: it attaches its matched values to the request
	// directly, while SetPathValue on a fresh request allocates a backing map and turns every
	// PathValue read into a map lookup. Exact routes (no params) and patterns the second match
	// is worst at — three or more wildcards, or a trailing "{name...}" — stay on the direct
	// call instead. Decided once at registration.
	nativeMatch bool
}

// routedHandler marks the handlers Router.Handle registers on the Mux so ServeHTTP can recognize
// them. The mark is a pointer so ServeHTTP's identity comparison can never hit the runtime panic
// that comparing two http.Handler values with non-comparable dynamic types (http.HandlerFunc, for
// example) would cause.
type routedHandler struct {
	http.Handler
}

// routeParam describes one wildcard of a registered pattern: the parameter name, the index of the
// pattern segment it occupies when the path is split on "/", and whether it is a trailing
// "{name...}" wildcard that captures the remaining segments.
type routeParam struct {
	name     string
	segIndex int
	tail     bool
}

// NewRouter intialises, creates, and then returns a pointer to a Router.
func NewRouter() *Router {
	rt := &Router{Mux: http.NewServeMux()}

	emptyHandlers := map[int]http.Handler{}
	rt.errorHandlers.Store(&emptyHandlers)
	emptyRoutes := map[string]registeredRoute{}
	rt.routes.Store(&emptyRoutes)
	return rt
}

// ServeHTTP allows the Router to fulfill the http.Handler interface, meaning that we can use it as
// a handler for the underlying HTTP request multiplexer (which by default is a http.ServeMux).
//
// We also intercept any error handlers returned by the underlying mux, and replace them with any
// custom error handlers that have been registered. When no error handler is registered at all —
// a bare Router, or an App that registers no custom handlers — nothing can be intercepted, so
// every request goes straight to the mux and costs exactly what plain net/http would.
//
// When interception is active, the mux's Handler method answers a single match per request. That
// method does not populate named path wildcards (only ServeHTTP does), so matched patterns fall
// into one of two dispatch styles: exact and heavyweight patterns call the registered handler
// directly and re-apply the wildcards the mux matched, using pattern metadata parsed at
// registration time; one or two wildcard patterns instead let the mux re-match and fill its path
// values natively, because the second match is cheaper than the re-derivation. Anything we did
// not register ourselves (stdlib-generated canonical/host-slash redirects and the like) keeps the
// full stdlib ServeHTTP behavior, path values included.
//
// Interception is opt-in: with no error handlers the Router is a plain mux passthrough. Once an
// error handler is registered, matched requests pay for the Handler probe, and one- and
// two-wildcard patterns pay for a second mux match. That second match avoids the SetPathValue
// backing-map allocation on fresh requests, trading matching CPU for allocation parity with the
// standard library.
//
// Note: the per-request errorCapture instance used on the error path is pooled and must not be
// shared across concurrent requests.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Nothing registered means nothing to intercept: the mux's ServeHTTP is the final word for
	// every request, including its native 404/405 responses and its OPTIONS "*" answer. One
	// atomic load gates the entire interception machinery.
	if len(*rt.errorHandlers.Load()) == 0 {
		rt.Mux.ServeHTTP(w, r)
		return
	}

	// The mux answers the OPTIONS "*" request form with 400 inside ServeHTTP, before any
	// pattern matching. Hand that special case straight to the stdlib.
	if r.RequestURI == "*" {
		rt.Mux.ServeHTTP(w, r)
		return
	}

	handler, pattern := rt.Mux.Handler(r)

	// When ServeMux.Handler() returns an empty pattern, it means either:
	//
	// 1. No route matched (404)
	// 2. Method not allowed for matched pattern (405)
	//
	// In both cases, we execute the mux's error handler exactly once into a pooled errorCapture
	// and decide what to send: a custom error handler if registered, otherwise a replay of the
	// captured status and body. The handler is never executed a second time.
	//
	// Header() inside the capture delegates to w, so the handler's own headers (Allow on a 405,
	// Content-Type/nosniff on both) land on the real writer exactly as they would without the
	// capture — that is the observable behavior custom error handlers already rely on.
	if pattern == "" && handler != nil {
		ec := newErrorCapture(w)
		handler.ServeHTTP(ec, r)

		// Only consider a custom handler when the captured status is an error (not the default
		// 200 that a non-writing handler would leave behind).
		var customHandler http.Handler
		if ec.status != 0 && ec.status != http.StatusOK {
			customHandler = (*rt.errorHandlers.Load())[ec.status]
		}

		if customHandler != nil {
			// Return the capture to the pool before the custom handler writes to the real
			// writer, so the pooled body is never live while the real response is being built.
			ec.release()
			customHandler.ServeHTTP(w, r)
			return
		}

		// No custom handler: replay the single captured response instead of re-running the
		// mux's handler against the real writer.
		w.WriteHeader(ec.status)
		if ec.body.Len() > 0 {
			_, _ = w.Write(ec.body.Bytes())
		}
		ec.release()
		return
	}

	// Direct-dispatch fast path: the mux returned the very handler rmhttp registered for this
	// pattern, so there is no stdlib-generated behavior to replicate and, for exact and
	// heavyweight patterns, no reason to let it match twice. Apply the path values the mux
	// matched but will not expose, then run the handler directly.
	route, registered := (*rt.routes.Load())[pattern]
	if registered && handler == route.handler && !route.nativeMatch {
		if len(route.params) > 0 {
			// Matching used the escaped path (cleaned); the identity check above guarantees the
			// mux matched it without a redirect, so a leading slash is expected. CONNECT requests
			// are not canonicalized, so anything else falls back to the full stdlib path.
			if escapedPath := r.URL.EscapedPath(); len(escapedPath) > 0 && escapedPath[0] == '/' {
				setPathValues(r, escapedPath, route.params)
			}
		}
		r.Pattern = pattern
		handler.ServeHTTP(w, r)
		return
	}

	// Everything else is served by the mux itself, reproducing its exact behavior, path values
	// included: stdlib-generated handlers (canonical-path or host-slash redirect, etc.),
	// patterns registered directly on the Mux, and lightweight rmhttp patterns flagged for a
	// native second match (see registeredRoute.nativeMatch).
	rt.Mux.ServeHTTP(w, r)
}

// AddErrorHandler maps the passed response code and handler. These error handlers will be used
// instead of the http.Handler equivalents when available. The first handler registered for a
// given code wins; later registrations for the same code are ignored. Registering the first handler
// also enables the Router's interception path; see ServeHTTP for its request cost.
func (rt *Router) AddErrorHandler(code int, handler http.Handler) {
	rt.errorMu.Lock()
	defer rt.errorMu.Unlock()

	old := *rt.errorHandlers.Load()
	if _, exists := old[code]; exists {
		return
	}
	next := make(map[int]http.Handler, len(old)+1)
	maps.Copy(next, old)
	next[code] = handler
	rt.errorHandlers.Store(&next)
}

// HasErrorHandlers returns true if the Router has any error handlers registered.
func (rt *Router) HasErrorHandlers() bool {
	return len(*rt.errorHandlers.Load()) > 0
}

// Handle registers the passed Route with the underlying HTTP request multiplexer.
func (rt *Router) Handle(method string, pattern string, handler http.Handler) {
	key := fmt.Sprintf("%s %s", method, pattern)
	wrapped := &routedHandler{Handler: handler}
	rt.Mux.Handle(key, wrapped)

	route := registeredRoute{handler: wrapped}
	if params, ok := parsePathParams(pattern); ok {
		route.params = params
		// A "{name...}" wildcard may only be the final segment, so checking the last param
		// covers the tail case. See registeredRoute.nativeMatch for the trade-off.
		route.nativeMatch = len(params) > 0 && len(params) <= 2 && !params[len(params)-1].tail
	} else if strings.Contains(pattern, "{") {
		// A wildcarded shape the fast path cannot re-derive (a wildcard before a trailing slash,
		// say): the mux must serve the request so no path value is lost.
		route.nativeMatch = true
	}

	// Clone-on-store so a concurrent ServeHTTP never observes a partially updated map. A request
	// that matches in the Mux just before the snapshot lands simply misses the fast path and
	// falls through to the full stdlib route — correct, if briefly unoptimized.
	rt.routeMu.Lock()
	defer rt.routeMu.Unlock()

	old := *rt.routes.Load()
	next := make(map[string]registeredRoute, len(old)+1)
	maps.Copy(next, old)
	next[key] = route
	rt.routes.Store(&next)
}

// parsePathParams extracts the path parameters from a registered path pattern. Patterns that the
// single-match fast path cannot reproduce exactly — the empty pattern, patterns with a trailing
// slash (which the mux compiles to an anonymous wildcard), anonymous "{...}" wildcards and other
// unusual segment shapes — report ok=false so their requests keep the full stdlib ServeHTTP path.
// Registration-time only, so the allocation from splitting is irrelevant.
func parsePathParams(pattern string) ([]routeParam, bool) {
	if pattern == "" || pattern[0] != '/' || pattern[len(pattern)-1] == '/' {
		return nil, false
	}

	var (
		params  []routeParam
		lastIdx int
		tailIdx = -1
	)
	i := 0
	for seg := range strings.SplitSeq(pattern, "/") {
		lastIdx = i
		if i > 0 && strings.HasPrefix(seg, "{") {
			if !strings.HasSuffix(seg, "}") {
				return nil, false
			}
			name, isTail := strings.CutSuffix(seg[1:len(seg)-1], "...")
			if name == "" || name == "$" || strings.Contains(name, "{") {
				return nil, false // anonymous, {$} or otherwise unusual wildcard
			}
			if isTail {
				tailIdx = i
			}
			params = append(params, routeParam{name: name, segIndex: i, tail: isTail})
		}
		i++
	}
	// A "{name...}" wildcard may only appear as the final segment.
	if tailIdx >= 0 && tailIdx != lastIdx {
		return nil, false
	}
	return params, true
}

// setPathValues applies every wildcard the mux matched to r in one pass over the escaped path.
// Segments are split on "/" exactly as the mux's routing tree split them: each captured value is
// unescaped with url.PathUnescape (falling back to raw text when invalid), and a tail wildcard
// captures the remaining segments without their leading slash.
//
// An empty value is still applied when r already holds a non-empty value for that name. Tail
// wildcards can legitimately match an empty remainder, and leaving a previous value in place would
// make a reused request report the wrong PathValue.
func setPathValues(r *http.Request, escapedPath string, params []routeParam) {
	pos := 1
	segIndex := 1
	last := params[len(params)-1].segIndex

	for segIndex <= last {
		end := len(escapedPath)
		if next := strings.IndexByte(escapedPath[pos:], '/'); next >= 0 {
			end = pos + next
		}

		for _, p := range params {
			if p.segIndex != segIndex {
				continue
			}
			value := escapedPath[pos:end]
			if p.tail {
				value = escapedPath[pos:]
			}
			value = pathUnescape(value)
			if value != "" || r.PathValue(p.name) != "" {
				r.SetPathValue(p.name, value)
			}
			break
		}

		if end == len(escapedPath) {
			break
		}
		pos = end + 1
		segIndex++
	}
}

// pathUnescape mirrors the stdlib mux behavior: an invalid escape sequence yields the raw text.
func pathUnescape(path string) string {
	unescaped, err := url.PathUnescape(path)
	if err != nil {
		return path
	}
	return unescaped
}
