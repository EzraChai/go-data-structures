package main

import "testing"

func TestAddTwoNumbers(t *testing.T) {
	firstNode := &ListNode{2, &ListNode{4, &ListNode{3, nil}}}
	secondNode := &ListNode{5, &ListNode{6, &ListNode{4, nil}}}
	ansNode := addTwoNumbers(firstNode, secondNode)

	if ansNode.Val != 7 || ansNode.Next.Val != 0 || ansNode.Next.Next.Val != 8 {
		t.Fatalf("expected ans is 807")
	}
}

func TestAddTwoNumbers2(t *testing.T) {
	firstNode := &ListNode{9, &ListNode{9, &ListNode{9, nil}}}
	secondNode := &ListNode{9, &ListNode{9,  nil}}
	ansNode := addTwoNumbers(firstNode, secondNode)

	if ansNode.Val != 8 || ansNode.Next.Val != 9 || ansNode.Next.Next.Val != 0 || ansNode.Next.Next.Next.Val != 1 {
		t.Fatalf("expected ans is 1098")
	}
}

func TestAddTwoNumbers3(t *testing.T) {
	firstNode := &ListNode{3, &ListNode{7, nil}}
	secondNode := &ListNode{9, &ListNode{2,  nil}}
	ansNode := addTwoNumbers(firstNode, secondNode)

	// currentNode := ansNode
	// for currentNode!= nil {
	// 	println(currentNode.Val)
	// 	currentNode = currentNode.Next
	// }
	if ansNode.Val != 2 || ansNode.Next.Val != 0 || ansNode.Next.Next.Val != 1 {
		t.Fatalf("expected ans is 1098")
	}
}