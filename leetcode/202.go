package main

// Happy Number

import (
	"fmt"
)

type TestCase struct {
	number int
	output bool
}

// Example 1:
// Input: n = 19
// Output: true
// Explanation:
// 1^2 + 9^2 = 82
// 8^2 + 2^2 = 68
// 6^2 + 8^2 = 100
// 1^2 + 0^2 + 0^2 = 1
//
// Example 2:
// Input: n = 2
// Output: false
func main() {
	first := &TestCase{19, true}
	fmt.Println(isHappy(first.number), " should be: ", first.output)

	second := &TestCase{2, false}
	fmt.Println(isHappy(second.number), " should be: ", second.output)
}

func isHappy(n int) bool {
	// return hashSet(n)
	return floydCycle(n)
}

func floydCycle(n int) bool {
	slow := n
	fast := n

	for {
		slow = sumOfSquareDigits(slow)
		fast = sumOfSquareDigits(sumOfSquareDigits(fast))

		if fast == 1 {
			return true
		}

		if slow == fast {
			return false
		}
	}
}

func hashSet(n int) bool {
	seen := make(map[int]struct{})

	for n != 1 {
		if _, exists := seen[n]; exists {
			return false
		}

		seen[n] = struct{}{}
		n = sumOfSquareDigits(n)
	}

	return true
}

func sumOfSquareDigits(n int) int {
	sum := 0

	for n > 0 {
		digit := n % 10
		sum += digit * digit
		n /= 10
	}

	return sum
}
