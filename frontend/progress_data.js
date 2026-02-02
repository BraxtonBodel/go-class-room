window.goProgress = {
    "xp": 150,
    "level": 2,
    "challenges": [
        {
            "Title": "Palindrome Check",
            "Date": "Feb 02",
            "Difficulty": "Medium",
            "Code": "package codingchallenges\n\n// Solución 2: Matemática (Sin conversión a String)\n// Time: O(log n) | Space: O(1)\nfunc IsPalindrome(x int) bool {\n\t// Casos base:\n\t// 1. Negativos: -121 invertido es 121-, no son iguales.\n\t// 2. Termina en 0: 10 invertido es 01, excepto si x es el 0 mismo.\n\tif x \u003c 0 || (x%10 == 0 \u0026\u0026 x != 0) {\n\t\treturn false\n\t}\n\n\trevertedNumber := 0\n\toriginalCopy := x\n\n\tfor originalCopy \u003e 0 {\n\t\t// 1. Obtenemos el último dígito\n\t\tdigit := originalCopy % 10\n\t\t// 2. Lo agregamos al número invertido (desplazando los existentes)\n\t\trevertedNumber = revertedNumber*10 + digit\n\t\t// 3. Removemos el último dígito del original\n\t\toriginalCopy = originalCopy / 10\n\t}\n\n\t// Comparamos si el número invertido es igual al original\n\treturn x == revertedNumber\n}\n"
        },
        {
            "Title": "Roman to Integer",
            "Date": "Feb 02",
            "Difficulty": "Easy",
            "Code": "package codingchallenges\n\nfunc ConvertRomanToInteger(s string) int {\n\t// 1. Mapa de valores: Asigna el valor entero a cada símbolo romano\n\tromanMap := map[byte]int{\n\t\t'I': 1,\n\t\t'V': 5,\n\t\t'X': 10,\n\t\t'L': 50,\n\t\t'C': 100,\n\t\t'D': 500,\n\t\t'M': 1000,\n\t}\n\n\ttotal := 0\n\tlength := len(s)\n\n\tfor i := 0; i \u003c length; i++ {\n\t\t// Obtenemos el valor del símbolo actual\n\t\tcurrentCharacter := romanMap[s[i]]\n\n\t\t// LOGICA DE RESTA:\n\t\t// Miramos al siguiente símbolo (i+1).\n\t\t// Si existe Y es mayor que el actual, significa que estamos en un caso sustractivo (ej: IV, IX).\n\t\tif i+1 \u003c length \u0026\u0026 romanMap[s[i+1]] \u003e currentCharacter {\n\t\t\ttotal -= currentCharacter // Restamos (ej: -1 en IV)\n\t\t} else {\n\t\t\ttotal += currentCharacter // Sumamos (caso normal: VI, o final del string)\n\t\t}\n\t}\n\n\treturn total\n}\n"
        },
        {
            "Title": "Longest Common Prefix",
            "Date": "Feb 02",
            "Difficulty": "Medium",
            "Code": "package codingchallenges\n\nfunc FindLongestCommonPrefix(strs []string) string {\n\t// commonPrefix no es necesario porque usamos slicing sobre strs[0] return strs[0][:i]\n\tfor i := 0; i \u003c len(strs[0]); i++ {\n\t\tcurrentCharacter := strs[0][i]\n\n\t\tfor j := 1; j \u003c len(strs); j++ {\n\t\t\t// Validamos que la palabra j tenga longitud suficiente\n\t\t\tif i == len(strs[j]) || strs[j][i] != currentCharacter {\n\t\t\t\t// Si fallamos (o la palabra es muy corta),\n\t\t\t\t// devolvemos lo que funcionó hasta AQUI (desde el inicio hasta i)\n\t\t\t\treturn strs[0][:i]\n\t\t\t}\n\t\t}\n\t}\n\t// Si el bucle termina, significa que la primera palabra entera es el prefijo\n\treturn strs[0]\n}\n"
        }
    ],
    "lastUpdate": "2026-02-02 01:32:30"
};