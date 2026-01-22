[click here for question](https://leetcode.com/problems/rotate-list/)

## Description

This is a simple exercise to rotate a linked list.

## Reasoning

To successfully rotate a list, we need to find the last node and do a simple switch the previous node now points to 1, the current one point at the head and the head now points at current. There are 2 edge cases to consider:

1. The list being null: This one is just an instant return
2. The rotation being greater than the size of the list: We can solve this by counting the nodes and doing a remainder operation on the rotation (this also covers cases where the size of the list is 1).
