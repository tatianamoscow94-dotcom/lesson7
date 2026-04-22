package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Print("Введите текст: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	text := strings.TrimSpace(scanner.Text())

	if text == "" {
		fmt.Println("Текст пуст")
		return
	}

	wordCounts := make(map[string]int)

	for _, word := range strings.Fields(text) {
		wordCounts[word]++
	}

	fmt.Println("\nЧастота слов:")
	for word, count := range wordCounts {
		fmt.Printf("  %q: %d раз\n", word, count)
	}
}
