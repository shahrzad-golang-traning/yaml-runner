package service

import (
	"encoding/json"
	"time"

	"yaml-runner/internal/models"
)

func CallAPI(api models.API) (string, time.Duration, error) {
	start := time.Now()
	req := MakeRequest(api.URL)
	byteBody := MakeCall(req)
	duration := time.Since(start)

	var result map[string]interface{}
	err := json.Unmarshal(byteBody, &result)
	if err != nil {
		return "", duration, err
	}

	formatted := FormatResponse(api.Name, result)
	return formatted, duration, nil
}
