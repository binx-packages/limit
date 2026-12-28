// The cases of speed.bx with golang.org/x/time/rate. It has no keys: a map with
// a lock and a limiter each, as its users write it.
package main

import (
	"fmt"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const calls = 4_000_000

type keyed struct {
	mu   sync.RWMutex
	all  map[string]*rate.Limiter
	rate rate.Limit
	b    int
}

func (k *keyed) allow(key string) bool {
	k.mu.RLock()
	l := k.all[key]
	k.mu.RUnlock()
	if l == nil {
		k.mu.Lock()
		if l = k.all[key]; l == nil {
			l = rate.NewLimiter(k.rate, k.b)
			k.all[key] = l
		}
		k.mu.Unlock()
	}
	return l.Allow()
}

func measure(what string, allow func(string) bool, keys []string, workers int) {
	var wg sync.WaitGroup
	passed := make([]int, workers*16)
	start := time.Now()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, k := 0, 0
			for i := 0; i < calls/workers; i++ {
				if allow(keys[k]) {
					n++
				}
				if k++; k == len(keys) {
					k = 0
				}
			}
			passed[w*16] = n
		}()
	}
	wg.Wait()
	ns := float64(time.Since(start).Nanoseconds()) / calls
	sum := 0
	for _, n := range passed {
		sum += n
	}
	fmt.Printf("%s|x/time/rate|%.1f|%d\n", what, ns, sum)
}

func main() {
	keys := make([]string, 10_000)
	for i := range keys {
		keys[i] = fmt.Sprintf("visitor %d", i)
	}
	day := rate.Every(24 * time.Hour)
	wide := day * 1e7
	one := func(r rate.Limit, b int) func(string) bool {
		l := rate.NewLimiter(r, b)
		return func(string) bool { return l.Allow() }
	}
	many := func() func(string) bool {
		k := &keyed{all: map[string]*rate.Limiter{}, rate: wide, b: 1e7}
		return k.allow
	}
	ana := []string{"ana"}
	measure("one limiter, passes", one(wide, 1e7), ana, 1)
	measure("one limiter, refused", one(day, 1), ana, 1)
	measure("10,000 keys", many(), keys, 1)
	measure("8 at once, one limiter", one(wide, 1e7), ana, 8)
	measure("8 at once, one limiter, refused", one(day, 1), ana, 8)
	measure("8 at once, 10,000 keys", many(), keys, 8)
}
