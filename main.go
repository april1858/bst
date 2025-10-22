package main

import (
	"cmp"
	"fmt"
)

type Node[T cmp.Ordered] struct {
	Key   T
	Value any
	Left  *Node[T]
	Right *Node[T]
}

type BinaryTree[T cmp.Ordered] struct {
	Root *Node[T]
}

// Insert добавляет новый элемент в дерево.
func (t *BinaryTree[T]) Insert(key T, value any) {
	if t.Root == nil {
		t.Root = &Node[T]{Key: key, Value: value}
		return
	}
	t.Root.insert(key, value)
}

func (n *Node[T]) insert(key T, value any) {
	if key < n.Key {
		if n.Left == nil {
			n.Left = &Node[T]{Key: key, Value: value}
		} else {
			n.Left.insert(key, value)
		}
	} else {
		if n.Right == nil {
			n.Right = &Node[T]{Key: key, Value: value}
		} else {
			n.Right.insert(key, value)
		}
	}
}

// Search ищет элемент в дереве.
func (t *BinaryTree[T]) Search(key T) bool {
	return t.Root.search(key)
}

func (n *Node[T]) search(key T) bool {
	if n == nil {
		return false
	}
	if key == n.Key {
		return true
	} else if key < n.Key {
		return n.Left.search(key)
	} else {
		return n.Right.search(key)
	}
}

func (t *BinaryTree[T]) Print() {
	t.Root.print()
}

func (n *Node[T]) print() bool {
	if n == nil {
		return false
	}
	fmt.Println("print - ", n.Value)
	return true
}
func main() {
	var bt BinaryTree[int]

	bt.Insert(10, "a")
	bt.Insert(5, "b")
	bt.Insert(15, "c")

	fmt.Println(bt.Search(10))
	bt.Print()
}
