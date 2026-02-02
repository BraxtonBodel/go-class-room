package codingchallenges

func ConvertRomanToInteger(s string) int {
	// 1. Mapa de valores: Asigna el valor entero a cada símbolo romano
	romanMap := map[byte]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}

	total := 0
	length := len(s)

	for i := 0; i < length; i++ {
		// Obtenemos el valor del símbolo actual
		currentCharacter := romanMap[s[i]]

		// LOGICA DE RESTA:
		// Miramos al siguiente símbolo (i+1).
		// Si existe Y es mayor que el actual, significa que estamos en un caso sustractivo (ej: IV, IX).
		if i+1 < length && romanMap[s[i+1]] > currentCharacter {
			total -= currentCharacter // Restamos (ej: -1 en IV)
		} else {
			total += currentCharacter // Sumamos (caso normal: VI, o final del string)
		}
	}

	return total
}
