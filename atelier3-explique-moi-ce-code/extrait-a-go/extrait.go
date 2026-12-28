package extraitago

import (
	"strings"
	"sync"
)

func compterMots(textes []string) map[int]int {
	type res struct{ i, n int }
	ch := make(chan res)
	var wg sync.WaitGroup
	for i, t := range textes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ch <- res{i, len(strings.Fields(t))}
		}()
	}
	go func() { wg.Wait(); close(ch) }()
	out := make(map[int]int, len(textes))
	for r := range ch {
		out[r.i] = r.n
	}
	return out
}
