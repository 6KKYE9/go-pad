package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"pad"
)

func main() {
	side := "right"
	padChar := ' '
	width := 10
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-side":
			if i+1 < len(args) {
				side = args[i+1]
				i++
			}
		case "-width":
			if i+1 < len(args) {
				if w, err := strconv.Atoi(args[i+1]); err == nil {
					width = w
				}
				i++
			}
		case "-pad":
			if i+1 < len(args) {
				r := []rune(args[i+1])
				if len(r) > 0 {
					padChar = r[0]
				}
				i++
			}
		}
	}
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := sc.Text()
		var out string
		switch side {
		case "left":
			out = pad.PadLeft(line, padChar, width)
		case "center":
			out = pad.PadCenter(line, padChar, width)
		default:
			out = pad.PadRight(line, padChar, width)
		}
		fmt.Println(out)
	}
}
