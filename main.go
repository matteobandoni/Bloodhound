/*
Project: Bloodhound
Author: Matteo Bandoni
Year: 2025

Bloodhound is a tool to search for a file within a directory tree.

Usage example:
  go run main.go <start_path> <file_name>
  go run main.go c:\Users\<USER_NAME>\Desktop\projects\Bloodhound\test test.txt

Copyright (c) 2025 Matteo Bandoni. All rights reserved.

This software is licensed under the MIT License.
See the LICENSE file for details.
*/

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Printf("Use: %s <start_path> <file_name>\n", os.Args[0])
		os.Exit(1)
	}

	root := os.Args[1]
	targetName := os.Args[2]

	/*
		Verify that the path exists and is a directory.
	*/
	info, err := os.Stat(root)
	if err != nil {
		fmt.Println("Path doesn't exist.")
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Println("Path is not a directory.")
		os.Exit(1)
	}

	numWorkers := runtime.NumCPU() * 2
	jobs := make(chan string, 1000)

	var wg sync.WaitGroup

	/*
		goroutine for adding a directory to the queue.
		if the buffer is full, the goroutine will block until the queue is not full.
		this is done to prevent the program from deadlocking.
	*/
	addDir := func(dir string) {
		wg.Add(1)
		go func() {
			jobs <- dir
		}()
	}

	/*
		add the root directory to the queue
	*/
	wg.Add(1)
	jobs <- root

	/*
		start the workers for processing the directories in the queue concurrently
		for search the target file
	*/
	for i := 0; i < numWorkers; i++ {
		go func(id int) {
			for dir := range jobs {
				entries, err := os.ReadDir(dir)
				if err != nil {
					// Error, skip this directory
					wg.Done()
					continue
				}
				for _, entry := range entries {
					path := filepath.Join(dir, entry.Name())
					if entry.IsDir() {
						// add the directory to the queue, if the buffer is full, no deadlock because of the goroutine
						addDir(path)
					} else if strings.EqualFold(entry.Name(), targetName) {
						fmt.Println("->", path)
					}
				}
				wg.Done()
			}
		}(i)
	}

	wg.Wait()
	close(jobs)
	fmt.Println("Bloodhound finished.")
}
