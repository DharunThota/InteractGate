package processor

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/projectdiscovery/interactsh/pkg/server"
)

// ExportAsHAR exports interactions as HAR format
func ExportAsHAR(w http.ResponseWriter, url string, interactions []server.Interaction) {
	har := map[string]interface{}{
		"log": map[string]interface{}{
			"version": "1.2",
			"creator": map[string]string{
				"name":    "Interactsh Wrapper",
				"version": "1.0.0",
			},
			"entries": buildHAREntries(interactions),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.har", SanitizeFilename(url)))
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(har)
}

// buildHAREntries builds HAR entries from interactions
func buildHAREntries(interactions []server.Interaction) []map[string]interface{} {
	entries := []map[string]interface{}{}

	for _, interaction := range interactions {
		if interaction.Protocol != "http" && interaction.Protocol != "https" {
			continue // HAR only supports HTTP/HTTPS
		}

		entry := map[string]interface{}{
			"startedDateTime": interaction.Timestamp.Format(time.RFC3339),
			"time":            0,
			"request": map[string]interface{}{
				"method":      "GET",
				"url":         fmt.Sprintf("https://%s", interaction.FullId),
				"httpVersion": "HTTP/1.1",
				"headers":     []map[string]string{},
				"queryString": []map[string]string{},
				"bodySize":    0,
			},
			"response": map[string]interface{}{
				"status":      200,
				"statusText":  "OK",
				"httpVersion": "HTTP/1.1",
				"headers":     []map[string]string{},
				"content": map[string]interface{}{
					"size":     0,
					"mimeType": "text/html",
				},
				"bodySize": 0,
			},
			"cache":            map[string]interface{}{},
			"timings":          map[string]int{"send": 0, "wait": 0, "receive": 0},
			"serverIPAddress": ExtractIP(interaction.RemoteAddress),
		}
		entries = append(entries, entry)
	}

	return entries
}

// ExportAsCurl exports interactions as curl commands
func ExportAsCurl(w http.ResponseWriter, url string, interactions []server.Interaction) {
	var curlCommands strings.Builder
	curlCommands.WriteString(fmt.Sprintf("# Curl commands to replay interactions for %s\n", url))
	curlCommands.WriteString(fmt.Sprintf("# Generated at: %s\n\n", time.Now().Format(time.RFC3339)))

	for i, interaction := range interactions {
		if interaction.Protocol == "http" || interaction.Protocol == "https" {
			curlCommands.WriteString(fmt.Sprintf("# Interaction %d - %s from %s\n", i+1, interaction.Protocol, interaction.RemoteAddress))
			curlCommands.WriteString(fmt.Sprintf("curl -i 'https://%s'\n\n", interaction.FullId))
		} else if interaction.Protocol == "dns" {
			curlCommands.WriteString(fmt.Sprintf("# Interaction %d - DNS from %s\n", i+1, interaction.RemoteAddress))
			curlCommands.WriteString(fmt.Sprintf("nslookup %s\n", interaction.FullId))
			curlCommands.WriteString(fmt.Sprintf("# or: dig %s\n\n", interaction.FullId))
		}
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s-replay.sh", SanitizeFilename(url)))
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(curlCommands.String()))
}

// ExtractIP extracts IP from address (removes port)
func ExtractIP(address string) string {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return address
	}
	return host
}

// SanitizeFilename sanitizes filename for safe file export
func SanitizeFilename(filename string) string {
	// Remove special characters and limit length
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, filename)

	if len(safe) > 50 {
		safe = safe[:50]
	}
	return safe
}
