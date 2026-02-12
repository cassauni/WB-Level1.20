package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {

	fmt.Println("Введите строку")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	words := strings.Split(input, " ")
	for i, j := 0, len(words)-1; i < len(words)/2; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}

	output := strings.Join(words, " ")

	fmt.Println(output)
}
