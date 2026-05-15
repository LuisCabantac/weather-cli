package weather

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/LuisCabantac/weather-cli/internal/prompt"
)

type GeolocationItem struct {
	Name       string  `json:"name"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Country    string  `json:"country"`
	Population int64   `json:"population"`
}

type Geolocation struct {
	Results []GeolocationItem `json:"results"`
}

func RequestCoordinates(city, country string) (GeolocationItem, error) {
	var geolocation Geolocation
	err := Fetch(fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s", city), &geolocation)
	if err != nil {
		return GeolocationItem{}, err
	}

	for _, geoItem := range geolocation.Results {
		if strings.EqualFold(geoItem.Name, city) && strings.EqualFold(geoItem.Country, country) && geoItem.Population != 0 {
			return geoItem, nil
		}
	}

	if len(geolocation.Results) > 0 {
		fmt.Println("No match found. Here are related matches: ")
		choices := make(map[string]string)
		for i, geoItem := range geolocation.Results {
			if geoItem.Population != 0 {
				fmt.Printf("%v: %s, %s\n", i+1, geoItem.Name, geoItem.Country)
				choices[strconv.Itoa(i+1)] = geoItem.Name
			}
		}

		validAnswers := slices.Collect(maps.Keys(choices))

		if len(choices) != 0 {
			input := prompt.PromptUntilValid("", validAnswers...)
			selectedIndex, _ := strconv.Atoi(input)
			for i, geoItem := range geolocation.Results {
				if geoItem.Population != 0 && i == selectedIndex-1 {
					return geoItem, nil
				}
			}
		}
	}

	return GeolocationItem{}, errors.New("No match found.")
}
