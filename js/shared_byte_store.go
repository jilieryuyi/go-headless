package goja

import (
	"encoding/binary"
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

// updateAt performs a read-modify-write while holding one exclusive lock.
// The operation is atomic with respect to every other sharedByteStore access.
func (s *sharedByteStore) updateAt(offset, size int, littleEndian bool, update func(uint64) uint64) (uint64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if offset < 0 || offset > len(s.data) || size < 1 || size > 8 || size > len(s.data)-offset {
		return 0, false
	}
	var old uint64
	switch size {
	case 1:
		old = uint64(s.data[offset])
	case 2:
		if littleEndian { old = uint64(binary.LittleEndian.Uint16(s.data[offset:])) } else { old = uint64(binary.BigEndian.Uint16(s.data[offset:])) }
	case 4:
		if littleEndian { old = uint64(binary.LittleEndian.Uint32(s.data[offset:])) } else { old = uint64(binary.BigEndian.Uint32(s.data[offset:])) }
	case 8:
		if littleEndian { old = binary.LittleEndian.Uint64(s.data[offset:]) } else { old = binary.BigEndian.Uint64(s.data[offset:]) }
	default:
		return 0, false
	}
	next := update(old)
	switch size {
	case 1:
		s.data[offset] = byte(next)
	case 2:
		if littleEndian { binary.LittleEndian.PutUint16(s.data[offset:], uint16(next)) } else { binary.BigEndian.PutUint16(s.data[offset:], uint16(next)) }
	case 4:
		if littleEndian { binary.LittleEndian.PutUint32(s.data[offset:], uint32(next)) } else { binary.BigEndian.PutUint32(s.data[offset:], uint32(next)) }
	case 8:
		if littleEndian { binary.LittleEndian.PutUint64(s.data[offset:], next) } else { binary.BigEndian.PutUint64(s.data[offset:], next) }
	}
	return old, true
}
