package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/sanduuvlad/concurrent-url-checker/internal/checker"
	"github.com/sanduuvlad/concurrent-url-checker/internal/input"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	args := os.Args[1:]

	URLs, err := input.GetURLs(args)
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, value := range URLs {
		checkStatus, err := checker.CheckURLStatus(ctx, value)
		if err != nil {
			fmt.Println(err)
		}

		fmt.Println(value, checkStatus)
	}
}
