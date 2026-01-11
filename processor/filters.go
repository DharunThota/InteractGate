package processor

import (
	"net"
	"strings"
	"time"

	"github.com/projectdiscovery/interactsh/pkg/server"
	"interactsh-wrapper/models"
)

// ApplyFilters applies smart filters to interactions
func ApplyFilters(interactions []server.Interaction, startTime, endTime *int64, filters *models.InteractionFilters, sessionCreatedAt time.Time) []models.InteractionResponse {
	filteredInteractions := []models.InteractionResponse{}
	seenIPs := make(map[string]bool)

	for _, interaction := range interactions {
		timestamp := interaction.Timestamp.Unix()

		// Apply timestamp filters
		if startTime != nil && timestamp < *startTime {
			continue
		}
		if endTime != nil && timestamp > *endTime {
			continue
		}

		// Apply smart filters if provided
		if filters != nil {
			// Protocol filter
			if len(filters.Protocols) > 0 {
				if !containsProtocol(filters.Protocols, interaction.Protocol) {
					continue
				}
			}

			// Unique IP filter
			if filters.UniqueIPOnly {
				ip := extractIP(interaction.RemoteAddress)
				if seenIPs[ip] {
					continue
				}
				seenIPs[ip] = true
			}

			// Exclude IPs filter
			if len(filters.ExcludeIPs) > 0 {
				ip := extractIP(interaction.RemoteAddress)
				if shouldExcludeIP(ip, filters.ExcludeIPs) {
					continue
				}
			}

			// Min delay filter
			if filters.MinDelay > 0 {
				delay := int(interaction.Timestamp.Sub(sessionCreatedAt).Seconds())
				if delay < filters.MinDelay {
					continue
				}
			}
		}

		filteredInteractions = append(filteredInteractions, models.ToInteractionResponse(interaction))
	}

	return filteredInteractions
}

// containsProtocol checks if protocol is in the list (case-insensitive)
func containsProtocol(protocols []string, protocol string) bool {
	for _, p := range protocols {
		if strings.EqualFold(p, protocol) {
			return true
		}
	}
	return false
}

// extractIP extracts IP from address (removes port)
func extractIP(address string) string {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return address // Return as-is if no port
	}
	return host
}

// shouldExcludeIP checks if IP should be excluded based on IP list or CIDR
func shouldExcludeIP(ip string, excludeList []string) bool {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}

	for _, exclude := range excludeList {
		// Check if it's a CIDR notation
		if strings.Contains(exclude, "/") {
			_, ipNet, err := net.ParseCIDR(exclude)
			if err == nil && ipNet.Contains(parsedIP) {
				return true
			}
		} else {
			// Direct IP match
			if ip == exclude {
				return true
			}
		}
	}
	return false
}
