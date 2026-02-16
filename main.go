package main

import "fmt"

func quickSort(arr []int) []int {
	if len(arr) < 2 {
		return arr
	}

	pivot := arr[0]
	var menores []int
	var maiores []int

	for _, v := range arr[1:] {
		if v <= pivot {
			menores = append(menores, v)
		} else {
			maiores = append(maiores, v)
		}
	}

	menores = quickSort(menores)
	maiores = quickSort(maiores)

	return append(append(menores, pivot), maiores...)
}

func main() {
	numeros := []int{9, 3, 7, 1, 5, 2, 8, 6, 4}
	ordenado := quickSort(numeros)

	fmt.Println("Original:", numeros)
	fmt.Println("Ordenado:", ordenado)
}
