package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/diff/v2"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "diff", Version: version, Manifest: diff.Manifest, Open: diff.Open,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
