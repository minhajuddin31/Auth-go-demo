package service

import (
	"sync"
	"time"
)

// TokenBlacklist manages invalidated tokens
type TokenBlacklist interface {
	// AddToken adds a token to the blacklist
	AddToken(token string, expiresAt int64) error
	// IsBlacklisted checks if a token is blacklisted
	IsBlacklisted(token string) bool
	// Cleanup removes expired tokens from blacklist
	Cleanup()
}

// tokenBlacklist is an in-memory implementation of TokenBlacklist
type tokenBlacklist struct {
	tokens map[string]int64 // token -> expiration time
	mutex  sync.RWMutex
}

// NewTokenBlacklist creates a new token blacklist
func NewTokenBlacklist() TokenBlacklist {
	blacklist := &tokenBlacklist{
		tokens: make(map[string]int64),
	}
	
	// Start cleanup goroutine
	go blacklist.cleanupRoutine()
	
	return blacklist
}

// AddToken adds a token to the blacklist
func (tb *tokenBlacklist) AddToken(token string, expiresAt int64) error {
	tb.mutex.Lock()
	defer tb.mutex.Unlock()
	
	tb.tokens[token] = expiresAt
	return nil
}

// IsBlacklisted checks if a token is blacklisted
func (tb *tokenBlacklist) IsBlacklisted(token string) bool {
	tb.mutex.RLock()
	defer tb.mutex.RUnlock()
	
	expiresAt, exists := tb.tokens[token]
	if !exists {
		return false
	}
	
	// Check if token has expired
	if time.Now().Unix() > expiresAt {
		// Remove expired token
		tb.mutex.RUnlock()
		tb.mutex.Lock()
		delete(tb.tokens, token)
		tb.mutex.Unlock()
		tb.mutex.RLock()
		return false
	}
	
	return true
}

// Cleanup removes expired tokens from blacklist
func (tb *tokenBlacklist) Cleanup() {
	tb.mutex.Lock()
	defer tb.mutex.Unlock()
	
	now := time.Now().Unix()
	for token, expiresAt := range tb.tokens {
		if now > expiresAt {
			delete(tb.tokens, token)
		}
	}
}

// cleanupRoutine runs periodic cleanup of expired tokens
func (tb *tokenBlacklist) cleanupRoutine() {
	ticker := time.NewTicker(1 * time.Hour) // Cleanup every hour
	defer ticker.Stop()
	
	for range ticker.C {
		tb.Cleanup()
	}
} 