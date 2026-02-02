package main

import (
	"fmt"
	"os"
	"time"

	codingchallenges "github.com/BraxtonBodel/Go/coding-challenges"
	"github.com/BraxtonBodel/Go/utils"
)

func main() {
	// Read actual code files for "Show Solved Code" feature
	palindromeCode, _ := os.ReadFile("coding-challenges/palindrome.go")
	romanCode, _ := os.ReadFile("coding-challenges/romanToInteger.go")
	lcpCode, _ := os.ReadFile("coding-challenges/longestCommonPrefix.go")

	// Helper to handle today's date
	today := time.Now().Format("Jan 02")

	// Challenges Log (Rich Data)
	completed := []utils.Challenge{
		{
			Title:      "Palindrome Check",
			Date:       today,
			Difficulty: "Medium",
			Code:       string(palindromeCode),
		},
		{
			Title:      "Roman to Integer",
			Date:       today,
			Difficulty: "Easy",
			Code:       string(romanCode),
		},
		{
			Title:      "Longest Common Prefix",
			Date:       today,
			Difficulty: "Medium",
			Code:       string(lcpCode),
		},
	}

	// Calculate XP
	xp := len(completed) * 50
	level := (xp / 100) + 1

	// Sync with Frontend
	utils.GenerateFrontendData(xp, level, completed)

	// Run Simulation
	prefixSlice := []string{"flowers", "flow", "flat"}
	fmt.Println("Running LCP Challenge:", codingchallenges.FindLongestCommonPrefix(prefixSlice))
}
