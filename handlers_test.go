package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetQueryParam(t *testing.T) {
	cases := []struct {
		name    string
		url     string
		want    string
		wantErr bool
	}{
		{"present", "/x?org=ysc", "ysc", false},
		{"missing", "/x", "", true},
		{"repeated", "/x?org=a&org=b", "", true},
		{"empty value", "/x?org=", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tc.url, nil)
			got, err := getQueryParam(r, "org")
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGetQueryParams(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/x?org=ysc&round=2019", nil)
	got, err := getQueryParams(r, []string{"org", "round"})
	require.NoError(t, err)
	assert.Equal(t, []string{"ysc", "2019"}, got)

	_, err = getQueryParams(r, []string{"org", "roundId"})
	assert.Error(t, err)

	r = httptest.NewRequest(http.MethodGet, "/x?org=a&org=b&round=1", nil)
	_, err = getQueryParams(r, []string{"org", "round"})
	assert.Error(t, err)
}

func TestCorsHandler(t *testing.T) {
	called := false
	h := GetCorsHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusTeapot)
	}))

	t.Run("regular request is passed through with headers", func(t *testing.T) {
		called = false
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.True(t, called)
		assert.Equal(t, http.StatusTeapot, rec.Code)
		assert.Equal(t, "http://localhost:3000", rec.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, AccessControlAllowHeaders, rec.Header().Get("Access-Control-Allow-Headers"))
		assert.Equal(t, "GET, POST, DELETE", rec.Header().Get("Access-Control-Allow-Methods"))
	})

	t.Run("preflight is answered without calling handler", func(t *testing.T) {
		called = false
		req := httptest.NewRequest(http.MethodOptions, "/x", nil)
		req.Header.Set("Origin", "http://example.com")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.False(t, called)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "http://example.com", rec.Header().Get("Access-Control-Allow-Origin"))
	})
}

func TestAuthMiddlewareRejectsBadHeaders(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true })
	h := GetAuthHandler(next)

	headers := map[string]string{
		"missing header":   "",
		"wrong scheme":     "Basic abc",
		"no token":         "Bearer",
		"too many parts":   "Bearer a b",
		"malformed bearer": "Bearer not-a-jwt",
	}
	for name, value := range headers {
		t.Run(name, func(t *testing.T) {
			called = false
			req := httptest.NewRequest(http.MethodGet, "/members?org=x", nil)
			if value != "" {
				req.Header.Set("Authorization", value)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			assert.False(t, called, "next handler must not run")
		})
	}
}

func TestAuthMiddlewareAllowsPreflight(t *testing.T) {
	called := false
	h := GetAuthHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	req := httptest.NewRequest(http.MethodOptions, "/members", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)
	assert.True(t, called)
}

func TestFakeAuthHandlerPassesThrough(t *testing.T) {
	called := false
	h := GetFakeAuthHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	assert.True(t, called)
}

func TestMiddlewareApplyOrder(t *testing.T) {
	var order []string
	wrap := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	mw := Middleware{MiddlewareHandlers: [](func(http.Handler) http.Handler){wrap("first"), wrap("second")}}
	h := mw.Apply(func(w http.ResponseWriter, r *http.Request) { order = append(order, "core") })
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	// last-registered middleware is outermost
	assert.Equal(t, []string{"second", "first", "core"}, order)
}

// handlerCase describes a request that is rejected before touching the database.
type handlerCase struct {
	name    string
	handler http.HandlerFunc
	method  string
	url     string
	body    string
	status  int
}

func TestHandlersRejectBadRequestsWithoutDB(t *testing.T) {
	cases := []handlerCase{
		{"members get missing org", GetMembersHandler, "GET", "/members", "", http.StatusBadRequest},
		{"members get wrong method", GetMembersHandler, "POST", "/members", "", http.StatusMethodNotAllowed},
		{"pairs missing org", GetPairsHandler, "GET", "/pairs", "", http.StatusBadRequest},
		{"pairs wrong method", GetPairsHandler, "POST", "/pairs", "", http.StatusMethodNotAllowed},
		{"rounds missing org", GetRoundsHandler, "GET", "/rounds", "", http.StatusBadRequest},
		{"rounds wrong method", GetRoundsHandler, "DELETE", "/rounds", "", http.StatusMethodNotAllowed},
		{"round put not allowed", RoundHandler, "PUT", "/round", "", http.StatusMethodNotAllowed},
		{"round add missing params", RoundHandler, "POST", "/round?org=ysc", "", http.StatusBadRequest},
		{"round reschedule missing params", RoundHandler, "POST", "/round?org=ysc&roundId=1", "", http.StatusBadRequest},
		{"round reschedule bad id", RoundHandler, "POST", "/round?org=ysc&round=2019-01-01&roundId=abc", "", http.StatusInternalServerError},
		{"add round wrong method", AddRoundHandler, "GET", "/round", "", http.StatusMethodNotAllowed},
		{"org create wrong method", CreateOrganizationHandler, "GET", "/org", "", http.StatusMethodNotAllowed},
		{"org create malformed body", CreateOrganizationHandler, "POST", "/org?admin=a@b.c", "not json", http.StatusBadRequest},
		{"org create missing admin", CreateOrganizationHandler, "POST", "/org", `{"organization":"ysc"}`, http.StatusBadRequest},
		{"orgs wrong method", GetOrganizationsHandler, "POST", "/orgs", "", http.StatusMethodNotAllowed},
		{"orgs missing admin", GetOrganizationsHandler, "GET", "/orgs", "", http.StatusBadRequest},
		{"crossmatch wrong method", CrossMatchTraitHandler, "GET", "/crossmatchtrait", "", http.StatusMethodNotAllowed},
		{"crossmatch missing org", CrossMatchTraitHandler, "POST", "/crossmatchtrait", "{}", http.StatusBadRequest},
		{"crossmatch malformed body", CrossMatchTraitHandler, "POST", "/crossmatchtrait?org=ysc", "nope", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.url, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			tc.handler(rec, req)
			assert.Equal(t, tc.status, rec.Code)
			assert.NotEmpty(t, rec.Body.String())
		})
	}
}

func TestErrorResponseBodyShape(t *testing.T) {
	rec := httptest.NewRecorder()
	GetPairsHandler(rec, httptest.NewRequest(http.MethodGet, "/pairs", nil))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), `"Message":"Request query parameters must contain org"`)
}
