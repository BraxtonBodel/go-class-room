package codingchallenges

import "testing"

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{121, true},
		{-121, false},
		{10, false},
		{0, true},
		{12321, true},
	}

	for _, test := range tests {
		result := IsPalindrome(test.input)
		if result != test.expected {
			t.Errorf("Para input %d: esperaba %t, obtuve %t",
				test.input, test.expected, result)
		}
	}
}
