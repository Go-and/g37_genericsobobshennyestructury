package main

import "fmt"

// Container - обёртка для значения любого типа.
type Container[T any] struct {
    Value T
}

func (c Container[T]) GetValue() T {
    return c.Value
}

func main() {
    intContainer := Container[int]{Value: 42}
    strContainer := Container[string]{Value: "Hello"}

    fmt.Println(intContainer.GetValue()) // 42
    fmt.Println(strContainer.GetValue()) // Hello
}