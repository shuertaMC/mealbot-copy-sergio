package main

import (
	"net/http"

	"github.com/johnamadeo/mealbot/internal/config"
)

const (
	// AccessControlAllowHeaders : Default allowed headers (override with CORS_ALLOWED_HEADERS) https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Access-Control-Allow-Headers
	AccessControlAllowHeaders = config.DefaultCORSAllowedHeaders
)

// GetCorsHandler : Create handler that sets up CORS policy https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS
//
// By default (CORS_ALLOWED_ORIGINS unset) the request's Origin is reflected, as before. If CORS_ALLOWED_ORIGINS
// lists origins, only those are echoed back in Access-Control-Allow-Origin.
func GetCorsHandler(handler http.Handler) http.Handler {
	policy := config.Load().CORS

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if policy.AllowsOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Add("Access-Control-Allow-Headers", policy.AllowedHeaders)
		w.Header().Add("Access-Control-Allow-Methods", policy.AllowedMethods)

		if r.Method == "OPTIONS" {
			return
		}

		handler.ServeHTTP(w, r)
	})
}
