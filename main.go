package main

import (
	"fmt"

	codingchallenges "github.com/BraxtonBodel/Go/coding-challenges"
	// Correct module path
)

func main() {
	//palindrome
	// x := 121
	// fmt.Println(codingchallenges.IsPalindrome(x))

	prefixSlice := []string{"flowers", "flow", "flat"}
	fmt.Println(codingchallenges.FindLongestCommonPrefix(prefixSlice))
}
