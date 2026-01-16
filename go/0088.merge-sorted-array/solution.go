// Created by Matheus Osório at 2026/01/15 21:43
// leetgo: dev
// https://leetcode.com/problems/merge-sorted-array/

package main

import (
	"bufio"
	"fmt"
	"os"

	. "github.com/j178/leetgo/testutils/go"
)

// @lc code=begin

func merge(nums1 []int, m int, nums2 []int, n int)  {
	end1, end2, arr_end := m-1, n-1, m + n - 1

	for end1 >= 0 && end2 >= 0 {
		var place int
		if nums1[end1] > nums2[end2] {
			place = nums1[end1]
			end1--
		} else {
			place = nums2[end2]
			end2--
		}
		
		nums1[arr_end] = place
		arr_end--
	}

	for end2 >= 0 {
		nums1[arr_end] = nums2[end2]
		arr_end--
		end2--
	}
}

// @lc code=end

func main() {
	stdin := bufio.NewReader(os.Stdin)
	nums1 := Deserialize[[]int](ReadLine(stdin))
	m := Deserialize[int](ReadLine(stdin))
	nums2 := Deserialize[[]int](ReadLine(stdin))
	n := Deserialize[int](ReadLine(stdin))
	merge(nums1, m, nums2, n)
	ans := nums1

	fmt.Println("\noutput:", Serialize(ans))
}
