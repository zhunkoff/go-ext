package syncx

import (
	"testing"
	"time"
)

func TestValueUpdateExclusiveLock(t *testing.T) {
	cases := []struct {
		name       string
		call       func(*Value[int]) int
		wantResult int
		wantFinal  int
	}{
		{"Get", func(v *Value[int]) int { return v.Get() }, 11, 11},
		{"Set", func(v *Value[int]) int { v.Set(20); return 0 }, 0, 20},
		{"Swap", func(v *Value[int]) int { return v.Swap(20) }, 11, 20},
		{"Update", func(v *Value[int]) int {
			return v.Update(func(current int) int { return current + 1 })
		}, 12, 12},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			v := NewValue(10)
			entered := make(chan int, 1)
			release := make(chan struct{}, 1)
			defer close(release)
			updated := make(chan int, 1)
			go func() {
				updated <- v.Update(func(current int) int {
					entered <- current
					<-release
					return current + 1
				})
			}()
			if got := awaitValue(t, entered); got != 10 {
				t.Errorf("callback received %d, want 10", got)
			}

			// Check the actual lock deterministically before starting a
			// competing call. A shared lock or an unlocked callback would
			// permit this read lock.
			if v.mu.TryRLock() {
				v.mu.RUnlock()
				t.Error("Update callback is not holding the exclusive lock")
			}

			started := make(chan struct{})
			result := make(chan int, 1)
			go func() {
				close(started)
				result <- tc.call(v)
			}()
			<-started
			var got int
			completed := false
			select {
			case got = <-result:
				completed = true
				t.Error("competing method completed before Update callback returned")
			case <-time.After(50 * time.Millisecond):
			}

			release <- struct{}{}
			if got := awaitValue(t, updated); got != 11 {
				t.Errorf("first Update returned %d, want 11", got)
			}
			if !completed {
				got = awaitValue(t, result)
			}
			if got != tc.wantResult {
				t.Errorf("competing method returned %d, want %d", got, tc.wantResult)
			}
			finalValue := make(chan int, 1)
			go func() { finalValue <- v.Get() }()
			if final := awaitValue(t, finalValue); final != tc.wantFinal {
				t.Errorf("final value %d, want %d", final, tc.wantFinal)
			}
		})
	}
}

func awaitValue(t *testing.T, ch <-chan int) int {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent operation did not complete")
		return 0
	}
}
