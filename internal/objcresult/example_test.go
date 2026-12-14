package objcresult_test

import (
	"context"
	"fmt"

	"github.com/tmc/apple/internal/objcresult"
)

func ExampleResult() {
	result := objcresult.New(func(v *int) { fmt.Println("released", *v) })
	first, second := 1, 2
	result.Deliver(&first)
	v, err := result.Wait(context.Background(), nil)
	fmt.Println(*v, err)
	result.Deliver(&second)
	// Output:
	// 1 <nil>
	// released 2
}
