package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	num1 := 42
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter text: ")
	str, _ := reader.ReadString('\n')
	fmt.Println(str)

	fmt.Print("Enter a number: ")
	str, _ = reader.ReadString('\n')
	fmt.Printf("You entered number: %v\n", str)
	f, err := strconv.ParseFloat(strings.TrimSpace(str), 64)
	i, err1 := strconv.ParseInt(strings.TrimSpace(str), 10, 64)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Value of number:", f)
	}

	if err1 != nil {
		fmt.Println(err1)
	} else {
		numc := int(i) + num1
		fmt.Println("sum number:", numc)
	}
}
