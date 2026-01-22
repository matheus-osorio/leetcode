// Created by Matheus Osório at 2026/01/21 22:29
// leetgo: dev
// https://leetcode.com/problems/rotate-list/

package main

import (
	"bufio"
	"fmt"
	"os"

	. "github.com/j178/leetgo/testutils/go"
)

// @lc code=begin

func rotateRight(head *ListNode, k int) *ListNode {
	if head == nil {
		return head
	}
	count := 0
	for current := head; current != nil; current = current.Next {
		count++
	}

	k = k % count

	for range k {
		current := head
		previous := head
		for current.Next != nil {
			previous = current
			current = current.Next
		}
		previous.Next = nil
		current.Next = head
		head = current
	}

	return head
}

// @lc code=end

func main() {
	stdin := bufio.NewReader(os.Stdin)
	head := Deserialize[*ListNode](ReadLine(stdin))
	k := Deserialize[int](ReadLine(stdin))
	ans := rotateRight(head, k)

	fmt.Println("\noutput:", Serialize(ans))
}
