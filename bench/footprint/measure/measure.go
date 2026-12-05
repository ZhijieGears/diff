package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

type pair struct{ Old, New string }

func pairs(dir string) []pair {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		panic(err)
	}
	var out []pair
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		var f struct {
			Cases []pair `json:"cases"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			panic(fmt.Errorf("%s: %w", p, err))
		}
		out = append(out, f.Cases...)
	}
	return out
}

func Run(each func(old, new string)) {
	ps := pairs(filepath.Join("..", "tests", "cases"))
	for range 10 {
		for _, p := range ps {
			func() {
				defer func() { _ = recover() }()
				each(p.Old, p.New)
			}()
		}
	}
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
	runtime.KeepAlive(ps)
	runtime.KeepAlive(each)
}
