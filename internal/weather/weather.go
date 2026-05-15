package weather

import "fmt"

type Weather struct {
	CurrentWeatherUnits struct {
		Temperature string `json:"temperature"`
	} `json:"current_weather_units"`
	CurrentWeather struct {
		Temperature float64 `json:"temperature"`
	} `json:"current_weather"`
}

func Request(city, country, unit string) (string, error) {
	geolocation, err := RequestCoordinates(city, country)
	if err != nil {
		return "", err
	}

	weather, err := RequestWeather(geolocation.Latitude, geolocation.Longitude, unit)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("It is %.0f%s in %s, %s", weather.CurrentWeather.Temperature, weather.CurrentWeatherUnits.Temperature, geolocation.Name, geolocation.Country), nil
}

func RequestWeather(latitude, longitude float64, unit string) (Weather, error) {
	var weather Weather
	var unitParam string
	if unit == "F" || unit == "f" {
		unitParam = "&temperature_unit=fahrenheit"
	}

	err := Fetch(fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current_weather=true%s", latitude, longitude, unitParam), &weather)
	if err != nil {
		return weather, err
	}

	return weather, nil
}
