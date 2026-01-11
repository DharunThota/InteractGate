package models

import (
	"time"

	"github.com/projectdiscovery/interactsh/pkg/server"
)

// GetURLResponse represents the response for creating a new URL
type GetURLResponse struct {
	SessionID string `json:"session_id"`
	URL       string `json:"url"`
	Message   string `json:"message"`
}

// GetInteractionsRequest represents the request for getting interactions
type GetInteractionsRequest struct {
	URL       string               `json:"url"`
	StartTime *int64               `json:"start_time,omitempty"` // Unix timestamp in seconds
	EndTime   *int64               `json:"end_time,omitempty"`   // Unix timestamp in seconds
	Filters   *InteractionFilters  `json:"filters,omitempty"`    // Smart filtering options
}

// InteractionFilters contains smart filtering options
type InteractionFilters struct {
	Protocols    []string `json:"protocols,omitempty"`     // Filter by protocol types: ["http", "dns", "smtp"]
	UniqueIPOnly bool     `json:"unique_only,omitempty"`   // Deduplicate by remote IP address
	ExcludeIPs   []string `json:"exclude_ips,omitempty"`   // Exclude specific IPs/CIDR ranges
	MinDelay     int      `json:"min_delay,omitempty"`     // Minimum delay in seconds from URL creation
}

// InteractionResponse represents a formatted interaction response
type InteractionResponse struct {
	Protocol      string    `json:"protocol"`
	FullID        string    `json:"full_id"`
	RemoteAddress string    `json:"remote_address"`
	Timestamp     time.Time `json:"timestamp"`
	RawRequest    string    `json:"raw_request,omitempty"`
	RawResponse   string    `json:"raw_response,omitempty"`
}

// GetInteractionsResponse represents the response with interactions
type GetInteractionsResponse struct {
	URL          string                `json:"url"`
	Count        int                   `json:"count"`
	Interactions []InteractionResponse `json:"interactions"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// ToInteractionResponse converts server.Interaction to InteractionResponse
func ToInteractionResponse(interaction server.Interaction) InteractionResponse {
	return InteractionResponse{
		Protocol:      interaction.Protocol,
		FullID:        interaction.FullId,
		RemoteAddress: interaction.RemoteAddress,
		Timestamp:     interaction.Timestamp,
		RawRequest:    interaction.RawRequest,
		RawResponse:   interaction.RawResponse,
	}
}
