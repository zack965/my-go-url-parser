package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <URL>")
		return
	}

	rawURL := os.Args[1]
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		fmt.Println("Error parsing URL:", err)
		return
	}

	// Extract host and port
	host := parsedURL.Hostname()
	port := parsedURL.Port()
	if port == "" {
		if parsedURL.Scheme == "http" {
			port = "80"
		} else if parsedURL.Scheme == "https" {
			port = "443"
		}
	}

	fmt.Println("Scheme:", parsedURL.Scheme)
	fmt.Println("Host:", host)
	fmt.Println("Port:", port)
	fmt.Println("Path:", parsedURL.Path)

	fmt.Println("Query Params:")
	queryParams := parsedURL.Query()
	if len(queryParams) == 0 {
		fmt.Println("  None")
	} else {
		for key, values := range queryParams {
			for _, value := range values {
				fmt.Printf("  %s = %s\n", key, value)
			}
		}
	}
}