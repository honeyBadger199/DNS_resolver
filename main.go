package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Print(os.Stderr, "insuffiencent parameters")
		os.Exit(1)
	}
	domainName := os.Args[1]
	answer, err := resolveDNSServer(domainName)
	if err == nil {
		for _, record := range answer {
			fmt.Println(record)
		}
	} else {
		fmt.Fprintf(os.Stderr, "Failed to resolve %s\n", answer)
		os.Exit(1)
	}
}
