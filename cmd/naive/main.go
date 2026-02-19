package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
)

func printMem() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("Alloc = %v KB\n", m.Alloc/1024)
	fmt.Printf("TotalAlloc = %v KB\n", m.TotalAlloc/1024)
	fmt.Printf("Sys = %v KB\n", m.Sys/1024)
	fmt.Printf("NumGC = %v\n", m.NumGC)
}

func main() {
	printMem()

	data, err := os.ReadFile("bigfile.log")
	if err != nil {
		panic(err)
	}

	lines := bytes.Split(data, []byte("\n"))
	fmt.Println("Total lines:", len(lines))

	printMem()
}

