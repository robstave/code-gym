package utils

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func hasCycle(head *ListNode) bool {

	if head == nil {
		return false
	}

	fast := head
	slow := head

	for fast != nil && fast.Next != nil && slow != nil {

		fast = fast.Next.Next
		slow = slow.Next

		if slow == fast {
			return true
		}
	}
	return false

}
