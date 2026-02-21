package main

import "fmt"
import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	fmt.Println("Mini Edge Proxy starting...")
	target, err := url.Parse("https://httpbin.org")
	if err != nil {
		log.Fatal(err)
	}

	// Create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(target)

	// Handle all incoming requests
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("Proxying request:", r.Method, r.URL.Path)
		proxy.ServeHTTP(w, r)
	})

	log.Println("Reverse proxy running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}


}