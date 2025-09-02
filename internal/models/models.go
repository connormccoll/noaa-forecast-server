package models

// ForecastRequest represents the request for a forecast
type ForecastRequest struct {
    LocationString string `json:"location" binding:"required"`
    ForecastType   string `json:"type"`
}

// ForecastResponse represents the response with forecast data
type ForecastResponse struct {
    Location    string      `json:"location"`
    ForecastURL string      `json:"forecast_url"`
    ZoneID      string      `json:"zone_id"`
    Type        string      `json:"type"`
    Forecast    interface{} `json:"forecast"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
    Error string `json:"error"`
}