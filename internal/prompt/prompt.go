package prompt

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func PromptUntilValid(question string, validAnswers ...string) string {
	var answer string
	scanner := bufio.NewScanner(os.Stdin)

	for {
		if len(question) != 0 {
			fmt.Println(question)
		}

		if !scanner.Scan() {
			fmt.Println("Failed to read user input")
			os.Exit(1)
		}

		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			fmt.Println("Please enter valid answer")
			continue
		}

		if len(validAnswers) > 0 && !slices.Contains(validAnswers, input) {
			fmt.Printf("%s is not a valid answer\n", input)
			continue
		}

		answer = input
		break
	}

	return answer
}
