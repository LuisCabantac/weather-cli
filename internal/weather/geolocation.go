package weather

import (
	"fmt"
	"strings"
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

	return GeolocationItem{}, fmt.Errorf("No match found. Here are related matches: %v", geolocation.Results)
}
