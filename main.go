package main

import (
	"hareta/cmd"
	"time"
)

func main() {

	time.Local = time.UTC
	cmd.Execute()

}
