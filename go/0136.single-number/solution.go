// Created by Matheus Osório at 2026/01/18 19:38
// leetgo: dev
// https://leetcode.com/problems/single-number/

package main

import (
	"bufio"
	"fmt"
	"os"

	. "github.com/j178/leetgo/testutils/go"
)

// @lc code=begin

func singleNumber(nums []int) (ans int) {
	var xor int
	for _, num := range nums {
		xor ^= num
	}
	return xor
}

// @lc code=end

func main() {
	stdin := bufio.NewReader(os.Stdin)
	nums := Deserialize[[]int](ReadLine(stdin))
	ans := singleNumber(nums)

	fmt.Println("\noutput:", Serialize(ans))
}
