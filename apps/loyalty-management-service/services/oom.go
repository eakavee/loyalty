package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	oomResponse "oolio/loyalty-management-service/models/res"
	"os"
)

func TransformOOMResponse(body []byte) (data *[]oomResponse.Data) {
	var response oomResponse.Response
	err := json.Unmarshal(body, &response)
	if err != nil {
		slog.Error("Error unmarshalling JSON:", slog.Any("error", err))
		return nil
	}

	return &response.Data
}

func RequestToOOM(method string, endPoint string) ([]byte, error) {
	oomServiceUrl := os.Getenv("OOM_SERVICE_HOST")
	oomLocationUrl := fmt.Sprintf("%s/management/%s", oomServiceUrl, endPoint)
	req, err := http.NewRequest(method, oomLocationUrl, nil)

	if err != nil {
		return nil, err
	}

	oomServiceHostApiToken := os.Getenv("OOM_SERVICE_HOST_API_TOKEN")
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", oomServiceHostApiToken))

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		slog.Error("Error fetching location: %s", slog.Any("error", err))
		return nil, err
	}
	defer res.Body.Close()
	body, readErr := io.ReadAll(res.Body)
	if readErr != nil {
		slog.Error("Error reading response body: %s", slog.Any("error", err))
		return nil, err
	}

	return body, nil
}

func GetLocations(orgId string) (*[]oomResponse.Data, error) {
	endPoint := fmt.Sprintf("org/%s/locations", orgId)
	body, err := RequestToOOM("GET", endPoint)
	if err != nil {
		return nil, err
	}
	locationsFromOOM := TransformOOMResponse(body)
	return locationsFromOOM, nil
}

func RetrieveLocation(orgId string, posLocationId string) (oomResponse.Data, error) {
	if posLocationId == "" {
		return oomResponse.Data{}, errors.New("location ID not set")
	}

	var loc oomResponse.Data

	endPoint := fmt.Sprintf("pos-location/%s/location", posLocationId)
	body, err := RequestToOOM("GET", endPoint)
	if err != nil {
    slog.Error("Something happened: %s", slog.Any("error", err))
		return oomResponse.Data{}, err
	}

	err = json.Unmarshal(body, &loc)
	if err != nil {
		slog.Error("Error unmarshalling JSON:", slog.Any("error", err))
		return oomResponse.Data{}, err
	}

	return loc, nil
}
