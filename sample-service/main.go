// sample-service is a small HTTP service used to demonstrate multi-cluster
// high availability. It exposes health and readiness endpoints that Route 53
// health checks and Kubernetes probes use, and it reports which cluster and
// region served the request so failover is observable.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

// ready is flipped to false to simulate an unhealthy instance during failover
// testing, via the /admin/unready endpoint.
var ready atomic.Bool

type info struct {
	Service string `json:"service"`
	Cluster string `json:"cluster"`
	Region  string `json:"region"`
	Time    string `json:"time"`
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	ready.Store(true)

	mux := http.NewServeMux()

	// Liveness: process is up. Route 53 and the kubelet hit this.
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Readiness: instance is ready to serve. Flipping this drives failover.
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if ready.Load() {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ready"))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("not ready"))
	})

	// Root returns which cluster and region served the request, so a failover
	// is visible in the response body.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(info{
			Service: "sample-service",
			Cluster: env("CLUSTER_NAME", "unknown"),
			Region:  env("AWS_REGION", "unknown"),
			Time:    time.Now().UTC().Format(time.RFC3339),
		})
	})

	// Test hook: mark this instance unready to simulate a cluster failure.
	mux.HandleFunc("/admin/unready", func(w http.ResponseWriter, r *http.Request) {
		ready.Store(false)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("instance marked unready"))
	})

	addr := ":" + env("PORT", "8080")
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("sample-service listening on %s (cluster=%s region=%s)",
		addr, env("CLUSTER_NAME", "unknown"), env("AWS_REGION", "unknown"))
	log.Fatal(srv.ListenAndServe())
}
