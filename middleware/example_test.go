package middleware_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"

	"github.com/cuonggt/tug/middleware"
)

// Headers sends the security headers every app wants: what a browser may
// sniff, send as the referrer, open, frame, and use of its powerful
// features; and with HSTS, to come back over HTTPS alone.
func ExampleHeaders() {
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	handler := middleware.Headers(middleware.HeadersConfig{HSTS: true})(page)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	for _, name := range []string{"X-Content-Type-Options", "Referrer-Policy", "X-Frame-Options", "Strict-Transport-Security"} {
		fmt.Println(name+":", rec.Header().Get(name))
	}
	fmt.Println(strings.Contains(rec.Header().Get("Permissions-Policy"), "camera=()"))
	// Output:
	// X-Content-Type-Options: nosniff
	// Referrer-Policy: strict-origin-when-cross-origin
	// X-Frame-Options: SAMEORIGIN
	// Strict-Transport-Security: max-age=31536000
	// true
}

// CSP sends a Content-Security-Policy whose scripts run by a nonce made for
// the response, which NonceFrom gives the page's tags.
func ExampleCSP() {
	handler := middleware.CSP(middleware.CSPConfig{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(len(middleware.NonceFrom(r.Context())) > 0)
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	// The nonce is new each time.
	nonce := regexp.MustCompile(`'nonce-[^']+'`)
	fmt.Println(nonce.ReplaceAllString(rec.Header().Get("Content-Security-Policy"), "'nonce-…'"))
	// Output:
	// true
	// default-src 'self'; script-src 'nonce-…' 'strict-dynamic'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'self'
}

// TrustProxies makes a request's address the client's, read from
// X-Forwarded-For past the proxies named, as a load balancer's, so the
// app's throttles count clients, not the proxy.
func ExampleTrustProxies() {
	handler := middleware.TrustProxies("10.0.0.0/8")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.RemoteAddr)
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "10.0.0.2:51234"
	req.Header.Set("X-Forwarded-For", "203.0.113.7, 10.0.0.9")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	// Output: 203.0.113.7:0
}

// CORS answers a browser's preflight from an origin named, so a page on
// that site can call the app's API.
func ExampleCORS() {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	handler := middleware.CORS("https://app.example.com")(api)
	req := httptest.NewRequest("OPTIONS", "/api/user", nil)
	req.Header.Set("Origin", "https://app.example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "Authorization")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	fmt.Println(rec.Code)
	for _, name := range []string{"Access-Control-Allow-Origin", "Access-Control-Allow-Methods", "Access-Control-Allow-Headers"} {
		fmt.Println(name+":", rec.Header().Get(name))
	}
	// Output:
	// 204
	// Access-Control-Allow-Origin: https://app.example.com
	// Access-Control-Allow-Methods: GET
	// Access-Control-Allow-Headers: Authorization
}
