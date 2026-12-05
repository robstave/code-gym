package utils

import "fmt"

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

// list is 0, n-1, 1, n-2
// spilt list
// reverse and mer

// printList prints each node's value on its own line.
func printList(head *ListNode) {
	fmt.Println("")
	fmt.Print("[")
	for node := head; node != nil; node = node.Next {
		fmt.Print(node.Val)
	}
	fmt.Println("]")
}

func splitList(head *ListNode) (first *ListNode, second *ListNode) {
	tail := head
	middle := head
	count := 0

	for tail.Next != nil {
		tail = tail.Next
		count++
		if count%2 == 0 {
			middle = middle.Next

		}
	}

	second = middle.Next
	// snip
	middle.Next = nil

	return head, second
}

func reverseTheList(second *ListNode) *ListNode {
	var prev *ListNode = nil
	var next *ListNode = nil

	current := second

	for current != nil {
		next = current.Next
		current.Next = prev
		prev = current
		current = next

	}
	return prev
}

func reorderList(head *ListNode) {

	if head == nil {
		return
	}

	head, second := splitList(head)

	// reverse list
	reversed := reverseTheList(second)

	// now merge

	//fmt.Println("rev")
	//printList(reversed)

	dummy := &ListNode{}
	pointer := dummy

	for head != nil && reversed != nil {

		pointer.Next = head
		head = head.Next
		pointer = pointer.Next

		pointer.Next = reversed
		reversed = reversed.Next
		pointer = pointer.Next

	}

	if head != nil {
		pointer.Next = head
	}

	head = dummy.Next

}
