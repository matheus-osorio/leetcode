[click here for question](https://leetcode.com/problems/merge-sorted-array)

## Description

To solve this, I used a similar technique to what would be used with merge sort. I travel the nums1 array in reverse, finding the biggest number possible. One of 2 things will happen: Numbers on nums1 are smaller, which, in this case, all numbers from nums2 will be added to nums1, while maintaining the numbers in nums1 in order, or the numbers from nums2 are smaller, which, in this case, the second for accounts for.

## Reasoning

The steps taken were:

1. create the variables that will travel through nums1 and nums2 (numbers only) and a third varibale to travel nums1 full-size (size of nums1 + nums2).
2. Travel it backwards, always putting the biggest number and receding the variable accordingly.
3. If nums1 ends first, it means that it has the bigger numbers, and so an adittional step is needed to transfer numbers from nums2 to nums1. If not, than numbers in nums1 are already in place.
