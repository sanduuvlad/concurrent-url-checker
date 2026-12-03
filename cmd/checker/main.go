package main

import (
	"fmt"
	"os"

	"github.com/sanduuvlad/concurrent-url-checker/internal/input"
)

func main() {
	args := os.Args[1:]

	URLs, err := input.GetURLs(args)
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, value := range URLs {
		fmt.Println(value)
	}
}
