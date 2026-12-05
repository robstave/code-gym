package utils

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func removeNthFromEnd(head *ListNode, n int) *ListNode {

	if head == nil {
		return nil
	}
	if head.Next == nil && n == 1 {
		return nil
	}

	fast := head
	pointer := head

	for fast != nil {

		fast = fast.Next
		if n < 0 {
			pointer = pointer.Next
		} else {
			n--
		}
	}
	//1 2 3 4 5 6 7  [ 3]->5
	//        p     f

	if n == 0 {
		return pointer.Next
	}

	pointer.Next = pointer.Next.Next

	return head
}
