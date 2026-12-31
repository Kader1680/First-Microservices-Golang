package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"

	"github.com/Kader1680/First-Microservices-Golang/api-gateway/internal/middleware"
)

//go:embed web
var webFiles embed.FS

func newProxy(addressUrl string) *httputil.ReverseProxy {
	// parse convert from string into structed url
	u, err := url.Parse(addressUrl)
	if err != nil {
		log.Fatalf("invalid proxy target %s: %v", addressUrl, err)
	}
	return httputil.NewSingleHostReverseProxy(u)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	orderURL := envOr("ORDER_SERVICE_URL", "http://localhost:3001")
	inventoryURL := envOr("INVENTORY_SERVICE_URL", "http://localhost:3002")
	notificationURL := envOr("NOTIFICATION_SERVICE_URL", "http://localhost:3003")
	port := envOr("GATEWAY_PORT", "8080")

	orderProxy := newProxy(orderURL)
	inventoryProxy := newProxy(inventoryURL)
	notificationProxy := newProxy(notificationURL)

	mux := http.NewServeMux()
	mux.Handle("/orders", orderProxy)
	mux.Handle("/orders/", orderProxy)
	mux.Handle("/inventory", inventoryProxy)
	mux.Handle("/inventory/", inventoryProxy)
	mux.Handle("/notifications", notificationProxy)
	mux.Handle("/notifications/", notificationProxy)

	webRoot, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatalf("unable to load frontend assets: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(webRoot)))


	// import my rate limiting 
	
	limiter := middleware.NewRateLimiter(35, 30, 30*time.Minute) // 5 req/s avg, burst of 10
	
	handler := loggingMiddleware(limiter.Middleware(mux))
	log.Printf("API Gateway running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}