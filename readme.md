# NOAA Forecast MCP Server

Provides NOAA forecasts via:
- MCP tools over stdio (for GitHub Copilot / other MCP clients)

## MCP Tools
1. resolve_zone(location)
2. forecast(zoneId, type?)
3. forecast_by_location(location, type?)

Free-form locations are geocoded (Nominatim) -> lat,lon -> NOAA zone -> forecast.

## Build & Run MCP
```bash
go build -o noaa-mcp ./cmd/mcp
./noaa-mcp