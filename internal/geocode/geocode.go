package geocode

import (
    "encoding/json"
    "errors"
    "fmt"
    "net/http"
    "net/url"
    "time"
)

type Result struct {
    Lat         string `json:"lat"`
    Lon         string `json:"lon"`
    DisplayName string `json:"display_name"`
}

var httpClient = &http.Client{Timeout: 8 * time.Second}

// Geocode converts a free-form location string to "lat,lon"
func Geocode(q string) (latlon string, display string, err error) {
    if q == "" {
        return "", "", errors.New("empty query")
    }
    u := fmt.Sprintf("https://nominatim.openstreetmap.org/search?format=json&limit=1&q=%s", url.QueryEscape(q))
    req, _ := http.NewRequest(http.MethodGet, u, nil)
    req.Header.Set("User-Agent", "noaa-forecast-mcp/0.1.0 (geocode)")
    resp, err := httpClient.Do(req)
    if err != nil {
        return "", "", err
    }
    defer resp.Body.Close()
    if resp.StatusCode != 200 {
        return "", "", fmt.Errorf("geocode status %d", resp.StatusCode)
    }
    var arr []Result
    if err := json.NewDecoder(resp.Body).Decode(&arr); err != nil {
        return "", "", err
    }
    if len(arr) == 0 {
        return "", "", errors.New("no results")
    }
    return fmt.Sprintf("%s,%s", arr[0].Lat, arr[0].Lon), arr[0].DisplayName, nil
}