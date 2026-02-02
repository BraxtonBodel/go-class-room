package ds

func WhatsInTheArray(s [3]string) string {
	var arr = s
	arrayMessage := ""
	for i := 0; i < len(arr); i++ {
		arrayMessage += " " + arr[i]
	}

	return arrayMessage
}

func GetArrElement(arr [5]int, index int) (int, bool) {

	//Se valida que el index no exceda el tamaño del array
	//Nota: Los arrays a diferencia de los slices tiene tamaño fijo
	if index < len(arr) {
		return arr[index], true
	}

	return 0, false
}
