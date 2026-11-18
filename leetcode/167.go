package main

// Two Sum II - Input Array Is Sorted

import (
	"fmt"
)

type TestCase struct {
	numbers  []int
	target   int
	expected []int
}

// Example 1
// Input: numbers = [2,7,11,15], target = 9
// Output: [1,2]
//
// Example 2
// Input: numbers = [2,3,4], target = 6
// Output: [1,3]
//
// Example 3
// Input: numbers = [-1,0], target = -1
// Output: [1,2]
func main() {
	first := &TestCase{[]int{2, 7, 11, 15}, 9, []int{1, 2}}
	fmt.Println(twoSum(first.numbers, first.target), " should be: ", first.expected)

	second := &TestCase{[]int{2, 3, 4}, 6, []int{1, 3}}
	fmt.Println(twoSum(second.numbers, second.target), " should be: ", second.expected)

	third := &TestCase{[]int{-1, 0}, -1, []int{1, 2}}
	fmt.Println(twoSum(third.numbers, third.target), " should be: ", third.expected)
}

func twoSum(numbers []int, target int) []int {
	seen := make(map[int]int)

	for i := 0; i < len(numbers); i++ {
		current := numbers[i]
		diff := target - current

		if _, ok := seen[diff]; ok {
			return []int{seen[diff], i + 1}
		}
		seen[current] = i + 1
	}
	panic("solution must exists")
}
