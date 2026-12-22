package main

import (
	"errors"
	"fmt"
)

type node[T any] struct {
	value T
	next  *node[T]
}

type Collection[T any] interface {
	Add(item T)
	Remove(item T) bool
	Contains(item T) bool
	Size() int
	Clear()
}

type LinkedList[T comparable] struct {
	head *node[T]
	size int
}

func NewLinkedList[T comparable]() *LinkedList[T] {
	return &LinkedList[T]{}
}

func Filter[T any](items []T, keep func(T) bool) []T {
	var result []T
	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}

type List[T any] interface {
	Collection[T]
	Get(index int) (T, error)
	Set(index int, item T) error
	Insert(index int, item T) error
	RemoveAt(index int) (T, error)
}

func (l *LinkedList[T]) Add(item T) {
	n := &node[T]{value: item}
	if l.head == nil {
		l.head = n
	} else {
		current := l.head
		for current.next != nil {
			current = current.next
		}
		current.next = n
	}
	l.size++
}

func (l *LinkedList[T]) Remove(item T) bool {
	var prev *node[T]
	current := l.head

	for current != nil {
		if current.value == item {
			if prev == nil {
				l.head = current.next
			} else {
				prev.next = current.next
			}
			l.size--
			return true
		}
		prev = current
		current = current.next
	}
	return false
}

func (l *LinkedList[T]) Contains(item T) bool {
	current := l.head
	for current != nil {
		if current.value == item {
			return true
		}
		current = current.next
	}
	return false
}

func (l *LinkedList[T]) Size() int {
	return l.size
}

func (l *LinkedList[T]) Clear() {
	l.head = nil
	l.size = 0
}

func (l *LinkedList[T]) Get(index int) (T, error) {
	var zero T
	if index < 0 || index >= l.size {
		return zero, errors.New("index out of bounds")
	}

	current := l.head
	for i := 0; i < index; i++ {
		current = current.next
	}
	return current.value, nil
}

func (l *LinkedList[T]) Set(index int, item T) error {
	if index < 0 || index >= l.size {
		return errors.New("index out of bounds")
	}
	current := l.head
	for i := 0; i < index; i++ {
		current = current.next
	}
	current.value = item
	return nil
}

func (l *LinkedList[T]) Insert(index int, item T) error {
	if index < 0 || index > l.size {
		return errors.New("index out of bounds")
	}
	n := &node[T]{value: item}
	if index == 0 {
		n.next = l.head
		l.head = n
	} else {
		current := l.head
		for i := 0; i < index-1; i++ {
			current = current.next
		}
		n.next = current.next
		current.next = n
	}
	l.size++
	return nil
}

func (l *LinkedList[T]) RemoveAt(index int) (T, error) {
	var zero T
	if index < 0 || index >= l.size {
		return zero, errors.New("index out of bounds")
	}
	var prev *node[T]
	current := l.head
	for i := 0; i < index; i++ {
		prev = current
		current = current.next
	}
	if prev == nil {
		l.head = current.next
	} else {
		prev.next = current.next
	}
	l.size--
	return current.value, nil
}

func PrintCollection[T any](c Collection[T]) {
	for i := 0; i < c.Size(); i++ {
		if list, ok := c.(List[T]); ok {
			val, _ := list.Get(i)
			fmt.Print(val, " ")
		}
	}
	fmt.Println()
}

func main() {
	ll := NewLinkedList[int]()
	ll.Add(1)
	ll.Add(2)
	ll.Add(3)
	ll.Insert(1, 15)
	PrintCollection(ll)
	val, _ := ll.Get(2)
	fmt.Println(val)
	ll.Set(2, 25)
	PrintCollection(ll)
	removed, _ := ll.RemoveAt(1)
	fmt.Println(removed)
	PrintCollection(ll)
}
