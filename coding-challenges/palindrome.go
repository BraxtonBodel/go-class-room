package codingchallenges

// Solución 2: Matemática (Sin conversión a String)
// Time: O(log n) | Space: O(1)
func IsPalindrome(x int) bool {
	// Casos base:
	// 1. Negativos: -121 invertido es 121-, no son iguales.
	// 2. Termina en 0: 10 invertido es 01, excepto si x es el 0 mismo.
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}

	revertedNumber := 0
	originalCopy := x

	for originalCopy > 0 {
		// 1. Obtenemos el último dígito
		digit := originalCopy % 10
		// 2. Lo agregamos al número invertido (desplazando los existentes)
		revertedNumber = revertedNumber*10 + digit
		// 3. Removemos el último dígito del original
		originalCopy = originalCopy / 10
	}

	// Comparamos si el número invertido es igual al original
	return x == revertedNumber
}
