package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

// isIPFromIndia checks if the IP is from India using ip-api.com
func isIPFromIndia(ip string) (bool, error) {
	if isReservedIP(ip) {
		log.Printf("Skipping GeoIP lookup for reserved IP: %s", ip)
		return true, nil
	}

	url := fmt.Sprintf("http://ip-api.com/json/%s", ip)
	resp, err := http.Get(url)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}

	var geoResp GeoIPResponse
	if err := json.Unmarshal(body, &geoResp); err != nil {
		return false, err
	}

	if geoResp.Status != "success" {
		return false, fmt.Errorf("geo lookup failed: %s", geoResp.Message)
	}

	return geoResp.Country == "India", nil
}
