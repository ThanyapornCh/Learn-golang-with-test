package main 

import (
	"fmt"
	"io"
	"os"
	"time"

	"go-with-test/math/Ch6/clockface"
)

func main() {
	t := time.Now()
	sh :=clockface.SecondHand(t)
	io.WriteString(os.Stdout, svgStart)
	io.WriteString(os.Stdout, bezel)
	io.WriteString(os.Stdout, secondHandTag(sh))
	io.WriteString(os.Stdout, svgEnd)
}

func secondHandTag(p clockface.Point) string {
	return fmt.Sprintf(`<line x1="150" y1="150" x2="%f" y2="%f" style="fill:none;stroke:#f1c40f;stroke-width:3px;"/>`, p.X, p.Y)
}

const svgStart = `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd">
<svg xmlns="http://www.w3.org/2000/svg" width="100%" height="100%" viewBox="0 0 300 300">
<g transform="translate(150 150)">
`
const bezel = `<circle cx="0" cy="0" r="100" style="fill:#fff;stroke:#000;stroke-width:2px;"/>`
const svgEnd = `</g></svg>`