// Lead Hunter - CLI tool for finding businesses without websites.
//
// This is the main entry point. All logic is delegated to the cmd package
// following Cobra's standard project layout.
package main

import "github.com/fbahesna/lead-hunter/cmd"

func main() {
	cmd.Execute()
}
