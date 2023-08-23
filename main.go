package main

import (
	"hareta/cmd"
	"time"
)

func main() {
	time.Local = time.UTC
	//fmt.Println("ahihi")
	cmd.Execute()
}
