package network

import "time"

const (
	retryTimeout   = 3 * time.Second
	defaultTimeout = 10 * time.Second
	// the API serves an HTML "Security Verification" page to requests
	// without a browser-like User-Agent
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)
