[click here for question](https://leetcode.com/problems/merge-sorted-array)

## Description

The problem needs to be in O(1) time and use constant space. Because each number appears twice, except for one, it makes for the perfect use-case of a XOR gate. Just XOR every number and whatever is left, is the number that hasn't been repeated.

## Reasoning

A XOR gate is an exclusive OR, meaning it allows for one of the inputs to be positive, but not both.
| A | B | Result
1 0 1
1 1 0
0 0 0
0 1 1

Because of this characteristic, the numbers will delete themselves:
XOR = 0000b -> add 0100b(4) -> XOR = 0100b(4) -> add 0100b(4) -> XOR = 0000b(0)

Conveniently, even when different numbers reutilize the same bit, it still works as expected:
XOR = 0000b(0) -> add 0010b(2) -> XOR = 0010b(2) -> add 0110b(6) -> XOR = 0100b(4) -> add 0010b(2) -> XOR = 0110b(6) -> add 0110b(6) -> XOR = 0000b(0)

By adding every number to the XOR, they will necessarily nullify themselves when repeated, meaning the final number stored in the xor variable wasn't repeated and is thus the answer.
