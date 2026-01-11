package processor

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/projectdiscovery/interactsh/pkg/client"
	"github.com/projectdiscovery/interactsh/pkg/server"
)

// Session represents a user session with an interactsh client
type Session struct {
	ID            string
	Client        *client.Client
	URL           string
	interactions  []server.Interaction
	createdAt     time.Time
	lastAccessAt  time.Time
	mu            sync.RWMutex
}

// GetInteractions returns interactions for the session
func (s *Session) GetInteractions() []server.Interaction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.interactions
}

// GetCreatedAt returns session creation time
func (s *Session) GetCreatedAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.createdAt
}

// SessionManager manages multiple user sessions
type SessionManager struct {
	sessions map[string]*Session
	mu       sync.RWMutex
}

// NewSessionManager creates a new session manager
func NewSessionManager() *SessionManager {
	sm := &SessionManager{
		sessions: make(map[string]*Session),
	}
	
	// Start cleanup routine for expired sessions (older than 1 hour)
	go sm.cleanupRoutine()
	
	return sm
}

// CreateSession creates a new interactsh session
func (sm *SessionManager) CreateSession() (*Session, error) {
	// Create new interactsh client
	interactshClient, err := client.New(client.DefaultOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to create interactsh client: %v", err)
	}

	sessionID := uuid.New().String()
	session := &Session{
		ID:            sessionID,
		Client:        interactshClient,
		URL:           interactshClient.URL(),
		interactions:  []server.Interaction{},
		createdAt:     time.Now(),
		lastAccessAt:  time.Now(),
	}

	// Start polling for interactions
	err = interactshClient.StartPolling(5*time.Second, func(interaction *server.Interaction) {
		session.mu.Lock()
		session.interactions = append(session.interactions, *interaction)
		session.mu.Unlock()
		log.Printf("[Session %s] Received interaction: %s %s from %s", 
			sessionID[:8], interaction.Protocol, interaction.FullId, interaction.RemoteAddress)
	})
	
	if err != nil {
		return nil, fmt.Errorf("failed to start polling: %v", err)
	}

	sm.mu.Lock()
	sm.sessions[sessionID] = session
	sm.mu.Unlock()

	log.Printf("Created new session: %s with URL: %s", sessionID[:8], session.URL)
	return session, nil
}

// GetSession retrieves a session by ID
func (sm *SessionManager) GetSession(sessionID string) (*Session, error) {
	sm.mu.RLock()
	session, exists := sm.sessions[sessionID]
	sm.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session not found")
	}

	// Update last access time
	session.mu.Lock()
	session.lastAccessAt = time.Now()
	session.mu.Unlock()

	return session, nil
}

// GetSessionByURL retrieves a session by URL
func (sm *SessionManager) GetSessionByURL(url string) (*Session, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	for _, session := range sm.sessions {
		if session.URL == url {
			session.mu.Lock()
			session.lastAccessAt = time.Now()
			session.mu.Unlock()
			return session, nil
		}
	}

	return nil, fmt.Errorf("session not found for URL: %s", url)
}

// GetActiveSessionCount returns the number of active sessions
func (sm *SessionManager) GetActiveSessionCount() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return len(sm.sessions)
}

// cleanupRoutine periodically removes expired sessions
func (sm *SessionManager) cleanupRoutine() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		sm.mu.Lock()
		now := time.Now()
		for sessionID, session := range sm.sessions {
			// Remove sessions inactive for more than 1 hour
			if now.Sub(session.lastAccessAt) > 1*time.Hour {
				session.Client.StopPolling()
				session.Client.Close()
				delete(sm.sessions, sessionID)
				log.Printf("Cleaned up expired session: %s", sessionID[:8])
			}
		}
		sm.mu.Unlock()
	}
}
