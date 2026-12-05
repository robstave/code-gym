package utils

// ListNode represents a node in a singly linked list.
type ListNode struct {
	Val  int
	Next *ListNode
}

// reverseList reverses a singly linked list and returns its new head.
func reverseList(head *ListNode) *ListNode {

	var prev *ListNode = nil
	var next *ListNode = nil
	current := head

	for current != nil {
		next = current.Next
		current.Next = prev
		prev = current
		current = next

	}
	return prev

}
