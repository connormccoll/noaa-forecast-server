package noaa

import (
    "encoding/json"
    "errors"
    "fmt"
    "net/http"
    "regexp"
    "strings"
    "time"
)

const (
    defaultUserAgent = "noaa-forecast-mcp/0.1.0 (github.com/connormccoll/noaa-forecast-server)"
    baseURL          = "https://api.weather.gov"
)

// Client NOAA API client
type Client struct {
    httpClient *http.Client
    userAgent  string
}

// Option functional option for Client
type Option func(*Client)

// WithHTTPClient inject custom http.Client
func WithHTTPClient(c *http.Client) Option {
    return func(cl *Client) {
        if c != nil {
            cl.httpClient = c
        }
    }
}

// WithUserAgent override User-Agent
func WithUserAgent(ua string) Option {
    return func(cl *Client) {
        if strings.TrimSpace(ua) != "" {
            cl.userAgent = ua
        }
    }
}

// NewClient create client
func NewClient(opts ...Option) *Client {
    cl := &Client{
        httpClient: &http.Client{Timeout: 12 * time.Second},
        userAgent:  defaultUserAgent,
    }
    for _, o := range opts {
        o(cl)
    }
    return cl
}

// internal point response subset
type pointResponse struct {
    Properties struct {
        ForecastZone     string `json:"forecastZone"`
        RelativeLocation struct {
            Properties struct {
                City  string `json:"city"`
                State string `json:"state"`
            } `json:"properties"`
        } `json:"relativeLocation"`
    } `json:"properties"`
}

// forecast response subset
type forecastResponse struct {
    Properties struct {
        Periods []Period `json:"periods"`
    } `json:"properties"`
}

// Period single forecast period
type Period struct {
    Name             string `json:"name"`
    StartTime        string `json:"startTime"`
    EndTime          string `json:"endTime"`
    Temperature      int    `json:"temperature"`
    TemperatureUnit  string `json:"temperatureUnit"`
    WindSpeed        string `json:"windSpeed"`
    WindDirection    string `json:"windDirection"`
    ShortForecast    string `json:"shortForecast"`
    DetailedForecast string `json:"detailedForecast"`
}

// ForecastResult aggregated convenience result
type ForecastResult struct {
    LocationName string   `json:"location_name"`
    ZoneID       string   `json:"zone_id"`
    ZoneType     string   `json:"zone_type"`
    SourceURL    string   `json:"source_url"`
    Periods      []Period `json:"periods"`
}

// ErrInvalidLocation invalid coordinate format
var ErrInvalidLocation = errors.New("invalid location format (expected 'lat,lon')")

var coordRe = regexp.MustCompile(`^\s*(-?\d+(\.\d+)?)\s*,\s*(-?\d+(\.\d+)?)\s*$`)

// parseCoords validates and normalizes "lat,lon"
func parseCoords(s string) (string, error) {
    if !coordRe.MatchString(s) {
        return "", ErrInvalidLocation
    }
    return strings.ReplaceAll(strings.TrimSpace(s), " ", ""), nil
}

// GetForecastZoneFromLocation expects "lat,lon" string
func (c *Client) GetForecastZoneFromLocation(location string) (zoneID string, humanLocation string, err error) {
    coords, err := parseCoords(location)
    if err != nil {
        return "", "", err
    }

    url := fmt.Sprintf("%s/points/%s", baseURL, coords)
    var pr pointResponse
    if err := c.doJSON(url, &pr); err != nil {
        return "", "", fmt.Errorf("points request failed: %w", err)
    }

    fz := pr.Properties.ForecastZone
    if fz == "" {
        return "", "", errors.New("forecastZone missing in response")
    }
    parts := strings.Split(fz, "/")
    zoneID = parts[len(parts)-1]

    city := pr.Properties.RelativeLocation.Properties.City
    state := pr.Properties.RelativeLocation.Properties.State
    humanLocation = strings.TrimSpace(strings.Join(filterNonEmpty(city, state), ", "))
    return zoneID, humanLocation, nil
}

// GetForecastFromZone fetches forecast periods
func (c *Client) GetForecastFromZone(zoneID, zoneType string) (periods []Period, sourceURL string, err error) {
    if zoneType == "" {
        zoneType = "land"
    }
    sourceURL = fmt.Sprintf("%s/zones/%s/%s/forecast", baseURL, zoneType, zoneID)
    var fr forecastResponse
    if err := c.doJSON(sourceURL, &fr); err != nil {
        return nil, sourceURL, fmt.Errorf("forecast request failed: %w", err)
    }
    return fr.Properties.Periods, sourceURL, nil
}

// GetForecast convenience wrapper
func (c *Client) GetForecast(location, zoneType string) (*ForecastResult, error) {
    zoneID, locName, err := c.GetForecastZoneFromLocation(location)
    if err != nil {
        return nil, err
    }
    periods, src, err := c.GetForecastFromZone(zoneID, zoneType)
    if err != nil {
        return nil, err
    }
    return &ForecastResult{
        LocationName: locName,
        ZoneID:       zoneID,
        ZoneType:     firstNonEmpty(zoneType, "land"),
        SourceURL:    src,
        Periods:      periods,
    }, nil
}

// doJSON helper
func (c *Client) doJSON(url string, target any) error {
    req, err := http.NewRequest(http.MethodGet, url, nil)
    if err != nil {
        return err
    }
    req.Header.Set("User-Agent", c.userAgent)
    req.Header.Set("Accept", "application/ld+json, application/json")

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode < 200 || resp.StatusCode > 299 {
        return fmt.Errorf("unexpected status %d for %s", resp.StatusCode, url)
    }
    dec := json.NewDecoder(resp.Body)
    if err := dec.Decode(target); err != nil {
        return fmt.Errorf("decode error: %w", err)
    }
    return nil
}

func filterNonEmpty(parts ...string) []string {
    out := make([]string, 0, len(parts))
    for _, p := range parts {
        if strings.TrimSpace(p) != "" {
            out = append(out, strings.TrimSpace(p))
        }
    }
    return out
}

func firstNonEmpty(vals ...string) string {
    for _, v := range vals {
        if strings.TrimSpace(v) != "" {
            return v
        }
    }
    return ""
}