package services

import (
	"encoding/json"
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
		slog.Error("Error unmarshalling JSON:", err)
		return nil
	}

	return &response.Data
}

func RequestToOOM(method string, orgId string, endPoint string) ([]byte, error) {
	oomServiceUrl := os.Getenv("OOM_SERVICE_HOST")
	oomLocationUrl := fmt.Sprintf("%s/management/org/%s/%s", oomServiceUrl, orgId, endPoint)

	req, err := http.NewRequest(method, oomLocationUrl, nil)

	if err != nil {
		return nil, err
	}

	oomServiceHostApiToken := os.Getenv("OOM_SERVICE_HOST_API_TOKEN")
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", oomServiceHostApiToken))

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		slog.Error("Error fetching location: %s", err)
		return nil, err
	}
	defer res.Body.Close()
	body, readErr := io.ReadAll(res.Body)
	if readErr != nil {
		slog.Error("Error reading response body: %s", err)
		return nil, err
	}

	return body, nil
}

func GetLocations(orgId string) (*[]oomResponse.Data, error) {
	body, err := RequestToOOM("GET", orgId, "locations")
	if err != nil {
		return nil, err
	}
	locationsFromOOM := TransformOOMResponse(body)
	return locationsFromOOM, nil
}
