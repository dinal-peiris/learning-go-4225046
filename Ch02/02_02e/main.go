package main

import (
	"fmt"
)

func main() {

	str1 := "The quick red fox"
	str2 := "jumped over"
	str3 := "the lazy brown dog."
	aNumber := 42

	fmt.Println(str1, str2, str3)
	stringLength, err := fmt.Println("The value is", aNumber)

	str4 := "Hello"
	str5 := "World"
	result := str4 + " " + str5
	fmt.Printf("Joined string :%v\n", result) // Output: Hello World

	if err == nil {
		fmt.Println("String length:", stringLength)
	}

	fmt.Printf("Value of number: %v\n", aNumber)

	fmt.Printf("Data type: %T\n", aNumber)
}
