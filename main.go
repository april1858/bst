package main

import (
	"cmp"
	"errors"
	"fmt"
)

type Node[T cmp.Ordered] struct {
	Key    T
	Value  any
	Parent *Node[T]
	Left   *Node[T]
	Right  *Node[T]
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
			n.Left = &Node[T]{Key: key, Value: value, Parent: n}
		} else {
			n.Left.insert(key, value)
		}
	} else {
		if n.Right == nil {
			n.Right = &Node[T]{Key: key, Value: value, Parent: n}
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
		fmt.Println("deleting node - ", root.Key)
		if root.Left == nil {
			root = root.Right
			fmt.Println("r - ", root)
			return nil
		} else if root.Right == nil {
			return root.Left
		} else {
			// Узел с двумя потомками: найдем минимальный узел в правом поддереве
			minNode := root.Right.minValueNode(root.Right)
			root.Key = minNode.Key
			fmt.Println("minNode - ", root.Key)
			// Удаляем минимальный узел из правого поддерева
			root.Right = root.Right.deleteN(root.Right, minNode.Key)
		}
	}
	return root
}

func (n *Node[T]) minValueNode(node *Node[T]) *Node[T] {
	current := node
	for current.Left != nil {
		current = current.Left
	}
	return current
}

// InOrderTraversal — обход дерева в порядке (LNR)
func (t *BinaryTree[T]) InOrderTraversal() {
	t.Root.inOrderTraversal()
}

func (n *Node[T]) inOrderTraversal() {
	if n == nil {
		return
	}
	n.Left.inOrderTraversal()
	fmt.Print(n.Value, " ")
	n.Right.inOrderTraversal()
}

func main() {
	var bt BinaryTree[int]

	bt.Insert(10, "a")
	bt.Insert(5, "b")
	bt.Insert(15, "c")
	bt.Insert(4, "x")

	bt.InOrderTraversal()

	a, err := bt.Search(15)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("search -", a)
	}
	bt.Delete(15)
	fmt.Println("root == ", bt.Root)

	fmt.Println("root.Left.Left - ", bt.Root.Left.Left)
	fmt.Println("root.Right -- ", bt.Root.Right)

	bt.InOrderTraversal()
}
