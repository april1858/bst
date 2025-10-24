package main

import (
	"cmp"
	"errors"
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
func (t *BinaryTree[T]) Search(key T) (any, error) {
	return t.Root.search(key)
}

func (n *Node[T]) search(key T) (any, error) {
	if n == nil {
		return nil, errors.New("not found")
	}
	if key == n.Key {
		return n.Value, nil
	} else if key < n.Key {
		return n.Left.search(key)
	} else {
		return n.Right.search(key)
	}
}

func (t *BinaryTree[T]) Delete(key T) {
	t.Root.deleteN(t.Root, key)
}

func (n *Node[T]) minValueNode(node *Node[T]) *Node[T] {
	current := node
	for current.Left != nil {
		current = current.Left
	}
	return current
}

func (n *Node[T]) deleteN(root *Node[T], key T) *Node[T] {
	if root == nil {
		return nil
	}
	if key < root.Key {
		root.Left.deleteN(root.Left, key)
	} else if key > root.Key {
		root.Right.deleteN(root.Right, key)
	} else {
		// Этот узел нужно удалить
		if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		} else {
			// Узел с двумя потомками: найдем минимальный узел в правом поддереве
			minNode := root.Right.minValueNode(root.Right)
			root.Key = minNode.Key
			// Удаляем минимальный узел из правого поддерева
			root.Right = root.Right.deleteN(root.Right, minNode.Key)
		}
	}
	return root
}

// InOrderTraversal — обход дерева в порядке (LNR)
func (n *Node[T]) InOrderTraversal() {
	if n == nil {
		return
	}
	n.Left.InOrderTraversal()
	fmt.Print(n.Value, " ")
	n.Right.InOrderTraversal()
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

	a, err := bt.Search(15)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(a)
	}
	bt.Delete(10)
	bt.Delete(5)
	bt.Delete(15)
	fmt.Println(bt.Root)
	fmt.Println(bt.Root.Left)
}
