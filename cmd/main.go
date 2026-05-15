package main

import (
	"fmt"
	"os"

	"github.com/LuisCabantac/weather-cli/internal/prompt"
	"github.com/LuisCabantac/weather-cli/internal/weather"
)

func main() {
	city := prompt.PromptUntilValid("What is your city?")
	country := prompt.PromptUntilValid("What is your country?")
	unit := prompt.PromptUntilValid("What temperature unit? (options: F/C)", "F", "f", "C", "c")
	fmt.Printf("You chose City of %s in %s with the temp unit of %s\n", city, country, unit)

	res, err := weather.Request(city, country, unit)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println(res)
}
