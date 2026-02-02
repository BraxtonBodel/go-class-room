package codingchallenges

func FindLongestCommonPrefix(strs []string) string {
	// commonPrefix no es necesario porque usamos slicing sobre strs[0] return strs[0][:i]
	for i := 0; i < len(strs[0]); i++ {
		currentCharacter := strs[0][i]

		for j := 1; j < len(strs); j++ {
			// Validamos que la palabra j tenga longitud suficiente
			if i == len(strs[j]) || strs[j][i] != currentCharacter {
				// Si fallamos (o la palabra es muy corta),
				// devolvemos lo que funcionó hasta AQUI (desde el inicio hasta i)
				return strs[0][:i]
			}
		}
	}
	// Si el bucle termina, significa que la primera palabra entera es el prefijo
	return strs[0]
}
