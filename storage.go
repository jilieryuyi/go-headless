package goheadless

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

// Storage is a concurrency-safe, insertion-ordered key/value store matching
// the core operations and ordering behavior of the Web Storage interface.
// It is an in-memory foundation; persistence and JavaScript bindings are separate stages.
type Storage struct {
	mu sync.RWMutex
	values map[string]string
	keys []string
}

// NewStorage creates an empty storage area.
func NewStorage() *Storage {
	return &Storage{values: make(map[string]string)}
}

// Length returns the number of stored keys.
func (s *Storage) Length() int {
	if s == nil { return 0 }
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.keys)
}

// GetItem returns a stored value and whether the key exists.
func (s *Storage) GetItem(key string) (string, bool) {
	if s == nil { return "", false }
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.values[key]
	return value, ok
}

// SetItem inserts or replaces a value. Replacing a key preserves its order.
func (s *Storage) SetItem(key, value string) {
	if s == nil { return }
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values == nil { s.values = make(map[string]string) }
	if _, exists := s.values[key]; !exists { s.keys = append(s.keys, key) }
	s.values[key] = value
}

// RemoveItem removes key if it exists.
func (s *Storage) RemoveItem(key string) {
	if s == nil { return }
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.values[key]; !exists { return }
	delete(s.values, key)
	for i, current := range s.keys {
		if current == key {
			copy(s.keys[i:], s.keys[i+1:])
			s.keys = s.keys[:len(s.keys)-1]
			break
		}
	}
}

// Clear removes every key.
func (s *Storage) Clear() {
	if s == nil { return }
	s.mu.Lock()
	s.values = make(map[string]string)
	s.keys = nil
	s.mu.Unlock()
}

// Key returns the key at index in insertion order.
func (s *Storage) Key(index int) (string, bool) {
	if s == nil { return "", false }
	s.mu.RLock()
	defer s.mu.RUnlock()
	if index < 0 || index >= len(s.keys) { return "", false }
	return s.keys[index], true
}

// LocalStorage returns the origin's storage area for this context. Equivalent
// origin spellings share a store; different contexts never share stores.
func (c *BrowserContext) LocalStorage(rawURL string) (*Storage, error) {
	if c == nil || c.browser == nil {
		return nil, errors.New("goheadless: browser context is not initialized")
	}
	origin, err := canonicalStorageOrigin(rawURL)
	if err != nil { return nil, err }
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed { return nil, errors.New("goheadless: browser context is closed") }
	if c.localStorage == nil { c.localStorage = make(map[string]*Storage) }
	storage := c.localStorage[origin]
	if storage == nil {
		storage = NewStorage()
		c.localStorage[origin] = storage
	}
	return storage, nil
}

// SessionStorage returns the storage area owned exclusively by this page.
func (p *Page) SessionStorage() *Storage {
	if p == nil { return nil }
	p.navigation.mu.Lock()
	closed := p.closed
	storage := p.sessionStorage
	p.navigation.mu.Unlock()
	if closed { return nil }
	return storage
}

func canonicalStorageOrigin(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil { return "", errors.New("goheadless: invalid storage origin URL") }
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Host == "" || u.User != nil {
		return "", errors.New("goheadless: storage origin must be an absolute HTTP(S) URL without user information")
	}
	host := strings.ToLower(u.Hostname())
	if host == "" { return "", errors.New("goheadless: storage origin host must not be empty") }
	port := u.Port()
	if port != "" {
		parsedPort, parseErr := strconv.Atoi(port)
		if parseErr != nil || parsedPort < 1 || parsedPort > 65535 {
			return "", errors.New("goheadless: storage origin has an invalid port")
		}
		port = strconv.Itoa(parsedPort)
		if (scheme == "http" && parsedPort == 80) || (scheme == "https" && parsedPort == 443) { port = "" }
	}
	if port != "" { host = net.JoinHostPort(host, port) } else if strings.Contains(host, ":") { host = "[" + host + "]" }
	return scheme + "://" + host, nil
}
