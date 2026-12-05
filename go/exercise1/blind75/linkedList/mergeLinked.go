package utils

// mergeTwoLists merges two sorted linked lists and returns the head of the
// merged list.

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

//  1 1 3 4
//  1 3 5
func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {

	if list1 == nil {
		return list2
	}

	if list2 == nil {
		return list1
	}

	head := &ListNode{}
	pointer := head

	for list1 != nil && list2 != nil {
		if list1.Val <= list2.Val {
			//println("l1:", list1.Val)
			pointer.Next = list1
			list1 = list1.Next

		} else {
			//println("l2:", list2.Val)
			pointer.Next = list2
			list2 = list2.Next
		}
		pointer = pointer.Next //advance

	}

	// tag on the rest
	if list1 == nil {
		pointer.Next = list2
	} else {
		pointer.Next = list1
	}

	return head.Next

}
