package main

import (
	"os"
	"time"

	"go-with-test/math/Ch7/clockface"
)

func main() {
	t := time.Now()
	clockface.SVGWriter(os.Stdout, t)
}