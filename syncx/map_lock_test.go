package syncx

import (
	"runtime"
	"testing"
	"time"
)

func TestMapStorage(t *testing.T) {
	for _, m := range []*Map[int, int]{new(Map[int, int]), NewMapWithCapacity[int, int](0), NewMap[int, int](nil)} {
		m.Get(1)
		m.Len()
		m.Delete(1)
		m.Snapshot()
		m.Range(func(int, int) bool { return true })
		if m.entries != nil {
			t.Fatal("empty observations initialized storage")
		}
		m.Set(1, 2)
		if m.entries == nil {
			t.Fatal("insertion did not initialize storage")
		}
		m.Clear()
		if m.entries != nil {
			t.Fatal("Clear retained storage")
		}
	}
	m := NewMapWithCapacity[int, int](128)
	if m.entries == nil {
		t.Fatal("positive hint did not initialize map")
	}
}

func TestMapCallbackLocks(t *testing.T) {
	for _, tc := range []struct {
		name   string
		shared bool
		call   func(*Map[int, int], func())
	}{
		{"Update", false, func(m *Map[int, int], pause func()) { m.Update(1, func(v int, _ bool) int { pause(); return v + 1 }) }},
		{"Range", true, func(m *Map[int, int], pause func()) { m.Range(func(int, int) bool { pause(); return false }) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMap(map[int]int{1: 10})
			entered := make(chan int, 1)
			release := make(chan struct{}, 1)
			defer close(release)
			finished := make(chan int, 1)
			go func() {
				tc.call(m, func() { entered <- 1; <-release })
				finished <- 1
			}()
			awaitValue(t, entered)
			if m.mu.TryLock() {
				m.mu.Unlock()
				t.Error("callback did not prevent writers")
			}
			readable := m.mu.TryRLock()
			if readable {
				m.mu.RUnlock()
			}
			if readable != tc.shared {
				t.Errorf("shared lock available: %v, want %v", readable, tc.shared)
			}
			if tc.shared {
				observed := make(chan int, 3)
				go func() {
					v, _ := m.Get(1)
					observed <- v
					observed <- m.Len()
					observed <- m.Snapshot()[1]
				}()
				if v := awaitValue(t, observed); v != 10 {
					t.Errorf("reader observed %d", v)
				}
				if n := awaitValue(t, observed); n != 1 {
					t.Errorf("Len observed %d, want 1", n)
				}
				if v := awaitValue(t, observed); v != 10 {
					t.Errorf("Snapshot observed %d", v)
				}
			}
			started := make(chan int, 1)
			written := make(chan int, 1)
			go func() { started <- 1; m.Set(2, 20); written <- 1 }()
			awaitValue(t, started)
			completed := false
			select {
			case <-written:
				completed = true
				t.Error("competing writer completed during callback")
			case <-time.After(30 * time.Millisecond):
			}
			release <- struct{}{}
			awaitValue(t, finished)
			if !completed {
				awaitValue(t, written)
			}
			if v, ok := m.Get(2); !ok || v != 20 {
				t.Errorf("writer did not store value: %d, %v", v, ok)
			}
			want := 11
			if tc.shared {
				want = 10
			}
			if v, ok := m.Get(1); !ok || v != want {
				t.Errorf("callback result %d, %v, want %d", v, ok, want)
			}
		})
	}
}

func TestMapRangeKeepsReadLockBetweenCallbacks(t *testing.T) {
	m := NewMap(map[int]int{1: 10, 2: 10})
	entered := make(chan int, 1)
	release := make(chan struct{}, 1)
	defer close(release)
	finished := make(chan int, 1)
	seen := make(map[int]int)
	go func() {
		m.Range(func(key, value int) bool {
			if len(seen) == 0 {
				entered <- key
				<-release
			}
			seen[key] = value
			return true
		})
		finished <- 1
	}()
	first := awaitValue(t, entered)
	other := 3 - first
	written := make(chan int, 1)
	go func() {
		m.Set(other, 20)
		written <- 1
	}()

	// The first callback holds a read lock. A new TryRLock fails once
	// the writer has registered for the exclusive lock. This ensures
	// the writer is queued before the traversal advances to the next
	// entry, regardless of iteration order or goroutine scheduling.
	deadline := time.After(5 * time.Second)
	for m.mu.TryRLock() {
		m.mu.RUnlock()
		select {
		case <-written:
			t.Fatal("writer completed before Range callback returned")
		case <-deadline:
			t.Fatal("writer did not queue behind Range")
		default:
			runtime.Gosched()
		}
	}
	release <- struct{}{}
	awaitValue(t, finished)
	awaitValue(t, written)
	if len(seen) != 2 || seen[first] != 10 || seen[other] != 10 {
		t.Errorf("Range observed %v, want both original values", seen)
	}
	if value, ok := m.Get(other); !ok || value != 20 {
		t.Errorf("writer stored %d, %v, want 20, true", value, ok)
	}
}
