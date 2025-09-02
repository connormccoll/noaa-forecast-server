package api

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"

    "github.com/connormccoll/noaa-forecast-server/internal/geocode"
    "github.com/connormccoll/noaa-forecast-server/internal/models"
    "github.com/connormccoll/noaa-forecast-server/internal/noaa"
)

// Handler represents the API handlers
type Handler struct {
    noaaClient *noaa.Client
}

// NewHandler creates a new API handler
func NewHandler(noaaClient *noaa.Client) *Handler {
    return &Handler{noaaClient: noaaClient}
}

// GetForecast handles the forecast request.
// Accepts either raw "lat,lon" coordinates or a free-form place string (geocoded).
func (h *Handler) GetForecast(c *gin.Context) {
    var req models.ForecastRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid JSON: " + err.Error()})
        return
    }
    if strings.TrimSpace(req.LocationString) == "" {
        c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "location is required"})
        return
    }

    zoneType := req.ForecastType
    if zoneType == "" {
        zoneType = "land"
    }

    loc := req.LocationString
    coords := loc
    // Try to parse as coords first (client validates format)
    if _, _, err := h.noaaClient.GetForecastZoneFromLocation(coords); err != nil {
        // Fall back to geocode
        gc, _, gErr := geocode.Geocode(loc)
        if gErr != nil {
            c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "location not recognized: " + gErr.Error()})
            return
        }
        coords = gc
    }

    zoneID, humanLoc, err := h.noaaClient.GetForecastZoneFromLocation(coords)
    if err != nil {
        c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "failed to resolve zone: " + err.Error()})
        return
    }

    periods, forecastURL, err := h.noaaClient.GetForecastFromZone(zoneID, zoneType)
    if err != nil {
        c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to fetch forecast: " + err.Error()})
        return
    }

    c.JSON(http.StatusOK, models.ForecastResponse{
        Location:    humanLoc,
        ForecastURL: forecastURL,
        ZoneID:      zoneID,
        Type:        zoneType,
        Forecast:    periods,
    })
}

// SetupRoutes sets up the API routes
func (h *Handler) SetupRoutes(router *gin.Engine) {
    router.POST("/forecast", h.GetForecast)
}