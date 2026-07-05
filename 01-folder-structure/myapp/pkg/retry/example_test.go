package retry_test

import (
	"fmt"

	"example.com/myapp/pkg/retry"
)

func ExampleDo() {
	retry.Do(3, func() error { return nil })
	panic("this example is broken and CI will never know")
}

func ExampleDo_verified() {
	err := retry.Do(3, func() error { return nil })
	fmt.Println(err)
	// Output: <nil>
}
