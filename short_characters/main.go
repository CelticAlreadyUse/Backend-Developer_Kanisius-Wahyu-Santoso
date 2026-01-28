package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Input one line of words (S): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	input = strings.ToLower(input)
	vowels := ""
	consonants := ""
	vowelSet := "aeiou"
	for _, ch := range input {
		if ch == ' ' {
			continue
		}
		if strings.ContainsRune(vowelSet, ch) {
			vowels += string(ch)
		} else {
			consonants += string(ch)
		}
	}
	fmt.Println("Vowel Characters:", vowels)
	fmt.Println("Consonant Characters:", consonants)
}
