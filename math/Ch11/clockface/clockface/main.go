package main

import (
	"os"
	"time"

	"go-with-test/math/Ch11/clockface"
)

func main() {
	t := time.Now()
	clockface.SVGWriter(os.Stdout, t)
}