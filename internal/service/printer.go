package service

import (
	"fmt"
)

func FormatResponse(name string, result map[string]interface{}) string {
	switch name {
	case "Weather":
		curr, ok := result["current_weather"].(map[string]interface{})
		if !ok {
			return "Invalid Weather API response"
		}
		return fmt.Sprintf("Temperature: %.1f°C\nWind: %.1f km/h", curr["temperature"], curr["windspeed"])

	case "IP Locator":
	return fmt.Sprintf("IP: %s", result["ip"])

	case "Cat Fact":
		return fmt.Sprintf("Fact: %s", result["fact"])

	default:
		return fmt.Sprintf("Raw response: %+v", result)
	}
}