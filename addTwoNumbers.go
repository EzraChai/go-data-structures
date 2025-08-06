package main

type ListNode struct {
	Val int
	Next *ListNode
}
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    newNode := &ListNode{}
	currentNode := newNode

	buffer := 0;
	for l1 != nil && l2 != nil {
		currentNode.Val = l1.Val + l2.Val + buffer

		if buffer > 0 {
			buffer--
		}
		if currentNode.Val >= 10 {
			currentNode.Val -= 10
			buffer++
		}
		
		l1 = l1.Next
		l2 = l2.Next

		if l1 != nil || l2 != nil {
			currentNode.Next = &ListNode{}
			currentNode = currentNode.Next
		}

	}

	for l1 != nil {
		currentNode.Val = l1.Val + buffer
		if buffer > 0 {
			buffer --
		}
		if currentNode.Val >= 10 {
			currentNode.Val -= 10
			buffer++
		}

		l1 = l1.Next

		if l1 != nil  {
			currentNode.Next = &ListNode{}
			currentNode = currentNode.Next
		}
	}
	for l2 != nil {
		currentNode.Val = l2.Val + buffer
		if buffer > 0 {
			buffer --
		}

		if currentNode.Val >= 10 {
			currentNode.Val -= 10
			buffer++
		}

		l2 = l2.Next

		if l2 != nil  {
			currentNode.Next = &ListNode{}
			currentNode = currentNode.Next
		}
	}
	if buffer != 0 {
		currentNode.Next = &ListNode{1,nil}
	}
	return newNode
}