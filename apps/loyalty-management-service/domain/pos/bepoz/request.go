// Support communication with Bepoz POS through XML API
package bepoz

import (
	"fmt"
	"io"
	"net/http"
	"oolio/loyalty-management-service/utils"
	"strings"
	"time"
)

func Request(xmlData string, timeout time.Duration, url string, key string) (string, error) {
	// Generate HMAC signature
	signature := utils.GenerateHMACSignature(xmlData, key)

	// Create HTTP request
	req, err := http.NewRequest("POST", url, strings.NewReader(xmlData))
	if err != nil {
		return "", fmt.Errorf("error creating request: %v", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("mac", signature)

	// Set up HTTP client with timeout
	client := &http.Client{
		Timeout: timeout,
	}

	// Send request
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response body: %v", err)
	}

	return string(body), nil
}
