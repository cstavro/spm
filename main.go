package main

import "github.com/cstavro/spm/cmd"

// version is set at build time via -X main.version=<tag>.
var version = "dev"

func main() {
	cmd.InitVersion(version)
	cmd.Execute()
}
