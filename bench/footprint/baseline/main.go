package main

import (
	"fmt"
	"runtime"

	_ "github.com/ZhijieGears/diff/v2/gen"
)

func main() {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
}
