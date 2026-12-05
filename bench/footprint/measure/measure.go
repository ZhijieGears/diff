package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

type Request map[string]json.RawMessage

func (r Request) Text(k string) string {
	var s string
	_ = json.Unmarshal(r[k], &s)
	return s
}

func requests(dir string) []Request {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		panic(err)
	}
	var out []Request
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		var f struct {
			Cases []struct {
				Request Request `json:"request"`
			} `json:"cases"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			panic(fmt.Errorf("%s: %w", p, err))
		}
		for _, c := range f.Cases {
			out = append(out, c.Request)
		}
	}
	return out
}

func Run(each func(r Request)) {
	ps := requests(filepath.Join("..", "tests", "cases"))
	for range 10 {
		for _, p := range ps {
			func() {
				defer func() { _ = recover() }()
				each(p)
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

func Each(array json.RawMessage, f func([]byte)) error {
	var items []json.RawMessage
	if err := json.Unmarshal(array, &items); err != nil {
		return err
	}
	for _, it := range items {
		f(it)
	}
	return nil
}
