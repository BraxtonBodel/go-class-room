package codingchallenges

import "testing"

func TestConvertRomanToInteger(t *testing.T) {
	tests := []struct {
		roman    string
		expected int
	}{
		{"III", 3},
		{"IV", 4},
		{"IX", 9},
		{"LVIII", 58},
		{"MCMXCIV", 1994},
	}

	for _, test := range tests {
		result := ConvertRomanToInteger(test.roman)
		if result != test.expected {
			t.Errorf("Para input '%s': esperaba %d, obtuve %d",
				test.roman, test.expected, result)
		}
	}
}
