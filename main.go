package main

import (
	"bufio"
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

func main() {
	args := os.Args
	if len(args) > 3 {
		log.Fatal("please only give two inputs pattern and file ")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	files := make(chan string, 5)
	results := make(chan string, 5)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case path, ok := <-files:
					if !ok {
						return
					}
					searchFile(ctx, path, args[1], results)
				case <-ctx.Done():
					return

				}
			}
		}() // this function start working only after the receiving of channel its like calling function

	}

	root := args[2] // set the starting root
	go func() {     // this will send the channel the files as independent channel
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() {
				files <- path // its like calling function in single concurrent program
			}
			return nil
		})
		close(files) // no more files
	}()

	// close results when all workers done
	go func() { // this will wait for all goroutine to finish
		wg.Wait()
		close(results)
	}()

	// print results
	for r := range results {
		fmt.Println(r)
	}

}

//seperate function

func searchFile(ctx context.Context, file string, pattern string, results chan string) {
	fil, err := os.Open(file)
	if err != nil {
		log.Fatal("something is wrong with file opening")
	}

	scanner := bufio.NewScanner(fil)
	var line = 0
	for scanner.Scan() {
		line++
		if strings.Contains(scanner.Text(), pattern) {
			select {
			case results <- fmt.Sprintf("%v   %s\n", line, scanner.Text()):
			case <-ctx.Done():
				return

			}
			if scanner.Err() != nil {
				break
			}

		}
	}
}
