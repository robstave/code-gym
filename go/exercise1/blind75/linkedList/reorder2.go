package utils

// reorderList2 rearranges the existing nodes in first, last, second, second-last order.
func reorderList2(head *ListNode) {
	if head == nil || head.Next == nil {
		return
	}

	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	second := slow.Next
	slow.Next = nil
	second = reverseList(second)

	first := head
	for second != nil {
		nextFirst, nextSecond := first.Next, second.Next
		first.Next = second
		second.Next = nextFirst
		first, second = nextFirst, nextSecond
	}
}
