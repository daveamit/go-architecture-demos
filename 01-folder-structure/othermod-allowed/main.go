package main

import (
	"fmt"

	"example.com/myapp/pkg/retry"
)

func main() {
	err := retry.Do(3, func() error { return nil })
	fmt.Println("retry.Do from another module:", err)
}
