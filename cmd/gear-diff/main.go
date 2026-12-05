package main

import (
	"fmt"
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/diff"
)

var version = "dev"

func main() {
	h, err := diff.Handler(diff.New())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "diff", Version: version, Manifest: diff.Manifest, Handler: h,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
