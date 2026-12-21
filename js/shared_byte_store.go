package goja

import (
	"errors"
	"sync"
)

// sharedByteStore is the synchronized byte storage used by future
// SharedArrayBuffer objects. It deliberately does not expose its backing
// slice: every access must pass through the lock so independent Runtime
// instances cannot race through an escaped []byte alias.
type sharedByteStore struct {
	mu   sync.RWMutex
	data []byte
}

var errNegativeSharedByteStoreSize = errors.New("shared byte store size must not be negative")

func newSharedByteStore(size int) (*sharedByteStore, error) {
	if size < 0 {
		return nil, errNegativeSharedByteStoreSize
	}
	return &sharedByteStore{data: make([]byte, size)}, nil
}

func (s *sharedByteStore) byteLength() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

func (s *sharedByteStore) readAt(offset int, dst []byte) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if offset < 0 || offset > len(s.data) || len(dst) > len(s.data)-offset {
		return false
	}
	copy(dst, s.data[offset:offset+len(dst)])
	return true
}

func (s *sharedByteStore) writeAt(offset int, src []byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if offset < 0 || offset > len(s.data) || len(src) > len(s.data)-offset {
		return false
	}
	copy(s.data[offset:offset+len(src)], src)
	return true
}
