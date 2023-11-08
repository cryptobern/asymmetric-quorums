// Package stack provides a stack data structure.
package stack

// Stack implements a stack.
type Stack[T any] struct {
	items []T
}

// New returns a new instance of [Stack].
func New[T any](capacity int) *Stack[T] {
	return &Stack[T]{
		items: make([]T, 0, capacity),
	}
}

// Size returns the size of the stack.
func (stack *Stack[T]) Size() int {
	return len(stack.items)
}

// Push adds a new item onto the stack.
func (stack *Stack[T]) Push(item T) {
	stack.items = append(stack.items, item)
}

// Pop removes and returns the topmost element of the stack.
//
// Will panic if the stack is empty.
func (stack *Stack[T]) Pop() T {
	if len(stack.items) == 0 {
		panic("Cannot pop from empty stack")
	}

	maxIdx := len(stack.items) - 1
	out := stack.items[maxIdx]
	stack.items = stack.items[:maxIdx]

	return out
}

// Clear empties the stack.
func (stack *Stack[T]) Clear() {
	stack.items = stack.items[0:0]
}
