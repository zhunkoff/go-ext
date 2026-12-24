package syncx_test

import (
	"fmt"
	"sync"

	"github.com/zhunkoff/go-ext/syncx"
)

func ExampleValue_Update() {
	var counter syncx.Value[int]
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Update(func(current int) int { return current + 1 })
		}()
	}
	wg.Wait()
	fmt.Println(counter.Get())
	// Output: 4
}

func ExampleMap_Update() {
	var counts syncx.Map[string, int]
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counts.Update("requests", func(current int, _ bool) int { return current + 1 })
		}()
	}
	wg.Wait()
	fmt.Println(counts.Get("requests"))
	// Output: 4 true
}
