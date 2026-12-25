package headlessjs

import (
	"encoding/binary"
	"errors"
	"sync"
	"time"
)

// sharedByteStore is the synchronized byte storage used by
// SharedArrayBuffer objects. It deliberately does not expose its backing
// slice: every access must pass through the lock so independent Runtime
// instances cannot race through an escaped []byte alias.
type sharedWaitKey struct {
	offset int
}

type sharedWaiter struct {
	ready  chan struct{}
	onWake func(string, *Runtime)

	mu        sync.Mutex
	timer     *time.Timer
	completed bool
}

func (w *sharedWaiter) setTimer(timer *time.Timer) {
	w.mu.Lock()
	if w.completed {
		timer.Stop()
	} else {
		w.timer = timer
	}
	w.mu.Unlock()
}

func (w *sharedWaiter) finish(status string, notifyingRuntime *Runtime) {
	w.mu.Lock()
	if w.completed {
		w.mu.Unlock()
		return
	}
	w.completed = true
	if w.timer != nil {
		w.timer.Stop()
	}
	onWake := w.onWake
	w.mu.Unlock()

	close(w.ready)
	if onWake != nil {
		onWake(status, notifyingRuntime)
	}
}

type sharedByteStore struct {
	mu      sync.RWMutex
	data    []byte
	waiters map[sharedWaitKey][]*sharedWaiter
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

func (s *sharedByteStore) loadAt(offset, size int, littleEndian bool) (uint64, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if offset < 0 || offset > len(s.data) || (size != 4 && size != 8) || size > len(s.data)-offset {
		return 0, false
	}
	if size == 4 {
		if littleEndian {
			return uint64(binary.LittleEndian.Uint32(s.data[offset:])), true
		}
		return uint64(binary.BigEndian.Uint32(s.data[offset:])), true
	}
	if littleEndian {
		return binary.LittleEndian.Uint64(s.data[offset:]), true
	}
	return binary.BigEndian.Uint64(s.data[offset:]), true
}

func (s *sharedByteStore) waitAt(offset, size int, littleEndian bool, expected uint64, onWake func(string, *Runtime)) (*sharedWaiter, bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if offset < 0 || offset > len(s.data) || (size != 4 && size != 8) || size > len(s.data)-offset {
		return nil, false, false
	}
	var current uint64
	if size == 4 {
		if littleEndian {
			current = uint64(binary.LittleEndian.Uint32(s.data[offset:]))
		} else {
			current = uint64(binary.BigEndian.Uint32(s.data[offset:]))
		}
	} else if littleEndian {
		current = binary.LittleEndian.Uint64(s.data[offset:])
	} else {
		current = binary.BigEndian.Uint64(s.data[offset:])
	}
	if current != expected {
		return nil, false, true
	}
	waiter := &sharedWaiter{ready: make(chan struct{}), onWake: onWake}
	key := sharedWaitKey{offset: offset}
	if s.waiters == nil {
		s.waiters = make(map[sharedWaitKey][]*sharedWaiter)
	}
	s.waiters[key] = append(s.waiters[key], waiter)
	return waiter, true, true
}

// removeWaiter reports false when notify already removed and woke the waiter.
func (s *sharedByteStore) removeWaiter(offset, size int, waiter *sharedWaiter) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := sharedWaitKey{offset: offset}
	queue := s.waiters[key]
	for i, candidate := range queue {
		if candidate == waiter {
			queue = append(queue[:i], queue[i+1:]...)
			if len(queue) == 0 {
				delete(s.waiters, key)
			} else {
				s.waiters[key] = queue
			}
			return true
		}
	}
	return false
}

func (s *sharedByteStore) notifyAt(offset, size, count int, notifyingRuntime *Runtime) int {
	if count <= 0 {
		return 0
	}
	s.mu.Lock()
	key := sharedWaitKey{offset: offset}
	queue := s.waiters[key]
	if len(queue) == 0 {
		s.mu.Unlock()
		return 0
	}
	n := count
	if n > len(queue) {
		n = len(queue)
	}
	selected := append([]*sharedWaiter(nil), queue[:n]...)
	if n == len(queue) {
		delete(s.waiters, key)
	} else {
		s.waiters[key] = queue[n:]
	}
	s.mu.Unlock()

	for _, waiter := range selected {
		waiter.finish("ok", notifyingRuntime)
	}
	return n
}

func (s *sharedByteStore) waiterCountAt(offset, size int) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.waiters[sharedWaitKey{offset: offset}])
}
