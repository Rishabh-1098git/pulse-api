package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Target struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

var targets = []Target{
	{Name: "Go Official Website", URL: "https://golang.org"},
	{Name: "GitHub", URL: "https://github.com"},
	{Name: "Google", URL: "https://google.com"},
	{Name: "Cloudflare", URL: "https://cloudflare.com"},
	{Name: "HTTPBin 200 OK", URL: "https://httpbin.org/status/200"},
	{Name: "HTTPBin 500 Error", URL: "https://httpbin.org/status/500"},
	{Name: "HTTPBin Slow (3s delay)", URL: "https://httpbin.org/delay/3"},
	{Name: "Razorpay", URL: "https://razorpay.com"},
	{Name: "Invalid URL - will go DOWN", URL: "https://this-url-does-not-exist-xyz.com"},
	{Name: "JSONPlaceholder API", URL: "https://jsonplaceholder.typicode.com/posts/1"},
}

func main() {
	fmt.Println("🌱 PulseAPI Seed Script")
	fmt.Println("========================")
	fmt.Printf("Adding %d targets to http://localhost:8080\n\n", len(targets))

	client := &http.Client{Timeout: 5 * time.Second}
	success := 0
	failed := 0

	for _, target := range targets {
		body, err := json.Marshal(target)
		if err != nil {
			fmt.Printf("❌ Failed to marshal %s: %v\n", target.Name, err)
			failed++
			continue
		}

		resp, err := client.Post(
			"http://localhost:8080/targets",
			"application/json",
			bytes.NewBuffer(body),
		)

		if err != nil {
			fmt.Printf("❌ Failed to add '%s': %v\n", target.Name, err)
			failed++
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusCreated {
			fmt.Printf("✅ Added: %s (%s)\n", target.Name, target.URL)
			success++
		} else {
			fmt.Printf("❌ Error adding '%s': status %d\n", target.Name, resp.StatusCode)
			failed++
		}

		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("\n========================")
	fmt.Printf("Done! ✅ %d added  ❌ %d failed\n", success, failed)
	fmt.Println("\nAb 30 seconds wait karo phir ye hit karo:")
	fmt.Println("GET http://localhost:8080/targets/1/history")
	fmt.Println("GET http://localhost:8080/targets/6/history  ← ye 'down' hoga!")
	fmt.Println("GET http://localhost:8080/targets/9/history  ← ye bhi 'down' hoga!")
}
