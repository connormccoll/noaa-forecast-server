package main

import (
    "bufio"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "strings"

    "github.com/connormccoll/noaa-forecast-server/internal/geocode"
    "github.com/connormccoll/noaa-forecast-server/internal/mcp"
    "github.com/connormccoll/noaa-forecast-server/internal/noaa"
)

func main() {
    client := noaa.NewClient()
    reader := bufio.NewReader(os.Stdin)
    encoder := json.NewEncoder(os.Stdout)

    write := func(resp mcp.Response) {
        resp.JsonRPC = "2.0"
        _ = encoder.Encode(resp)
    }

    for {
        line, err := reader.ReadBytes('\n')
        if err != nil {
            if err != io.EOF {
                write(mcp.Response{Error: &mcp.ErrorObject{Code: -32000, Message: err.Error()}})
            }
            return
        }
        if len(strings.TrimSpace(string(line))) == 0 {
            continue
        }
        var req mcp.Request
        if err := json.Unmarshal(line, &req); err != nil {
            write(mcp.Response{Error: &mcp.ErrorObject{Code: -32700, Message: "parse error"}})
            continue
        }

        switch req.Method {
        case "initialize":
            write(mcp.Response{
                ID: req.ID,
                Result: map[string]any{
                    "serverInfo": map[string]any{"name": "noaa-forecast-mcp", "version": "0.1.0"},
                    "capabilities": map[string]any{
                        "tools": map[string]any{},
                    },
                },
            })
        case "shutdown":
            write(mcp.Response{ID: req.ID, Result: map[string]any{}})
        case "exit":
            return
        case "tools/list":
            write(mcp.Response{
                ID: req.ID,
                Result: mcp.ToolListResult{
                    Tools: []mcp.Tool{
                        {
                            Name:        "resolve_zone",
                            Description: "Resolve a free-form location string to a NOAA forecast zone ID.",
                            InputSchema: map[string]any{
                                "type": "object",
                                "properties": map[string]any{
                                    "location": map[string]any{"type": "string"},
                                },
                                "required": []string{"location"},
                            },
                        },
                        {
                            Name:        "forecast",
                            Description: "Get forecast periods for a NOAA zone ID and optional type (default land).",
                            InputSchema: map[string]any{
                                "type": "object",
                                "properties": map[string]any{
                                    "zoneId": map[string]any{"type": "string"},
                                    "type":   map[string]any{"type": "string"},
                                },
                                "required": []string{"zoneId"},
                            },
                        },
                        {
                            Name:        "forecast_by_location",
                            Description: "Free-form location to forecast (geocode -> zone -> forecast).",
                            InputSchema: map[string]any{
                                "type": "object",
                                "properties": map[string]any{
                                    "location": map[string]any{"type": "string"},
                                    "type":     map[string]any{"type": "string"},
                                },
                                "required": []string{"location"},
                            },
                        },
                    },
                },
            })
        case "tools/call":
            nameVal, ok := req.Params["name"]
            if !ok {
                write(mcp.Response{ID: req.ID, Error: &mcp.ErrorObject{Code: -32602, Message: "missing tool name"}})
                continue
            }
            name := fmt.Sprintf("%v", nameVal)
            args, _ := req.Params["arguments"].(map[string]any)

            switch name {
            case "resolve_zone":
                loc := fmt.Sprintf("%v", args["location"])
                coords, display, err := geocode.Geocode(loc)
                if err != nil {
                    write(mcp.Response{ID: req.ID, Error: &mcp.ErrorObject{Code: -32010, Message: err.Error()}})
                    continue
                }
                zoneID, locLabel, err := client.GetForecastZoneFromLocation(coords)
                if err != nil {
                    write(mcp.Response{ID: req.ID, Error: &mcp.ErrorObject{Code: -32011, Message: err.Error()}})
                    continue
                }
                write(mcp.Response{
                    ID: req.ID,
                    Result: mcp.ToolCallResult{Content: []mcp.ToolCallContent{{
                        Type: "json",
                        Data: map[string]any{
                            "input":          loc,
                            "geocoded":       coords,
                            "display_name":   display,
                            "zone_id":        zoneID,
                            "location_label": locLabel,
                        },
                    }}},
                })
            case "forecast":
                zoneID := fmt.Sprintf("%v", args["zoneId"])
                zType := ""
                if v, ok := args["type"]; ok {
                    zType = fmt.Sprintf("%v", v)
                }
                periods, url, err := client.GetForecastFromZone(zoneID, zType)
                if err != nil {
                    write(mcp.Response{ID: req.ID, Error: &mcp.ErrorObject{Code: -32012, Message: err.Error()}})
                    continue
                }
                write(mcp.Response{
                    ID: req.ID,
                    Result: mcp.ToolCallResult{Content: []mcp.ToolCallContent{{
                        Type: "json",
                        Data: map[string]any{
                            "zone_id":    zoneID,
                            "type":       zType,
                            "source_url": url,
                            "periods":    periods,
                        },
                    }}},
                })
            case "forecast_by_location":
                loc := fmt.Sprintf("%v", args["location"])
                zType := ""
                if v, ok := args["type"]; ok {
                    zType = fmt.Sprintf("%v", v)
                }
                coords, display, err := geocode.Geocode(loc)
                if err != nil {
                    write(mcp.Response{ID: req.ID, Error: &mcp.ErrorObject{Code: -32010, Message: err.Error()}})
                    continue
                }
                zoneID, locLabel, err := client.GetForecastZoneFromLocation(coords)
                if err != nil {
                    write(mcp.Response{ID: req.ID, Error: &mcp.ErrorObject{Code: -32011, Message: err.Error()}})
                    continue
                }
                periods, url, err := client.GetForecastFromZone(zoneID, zType)
                if err != nil {
                    write(mcp.Response{ID: req.ID, Error: &mcp.ErrorObject{Code: -32012, Message: err.Error()}})
                    continue
                }
                write(mcp.Response{
                    ID: req.ID,
                    Result: mcp.ToolCallResult{Content: []mcp.ToolCallContent{{
                        Type: "json",
                        Data: map[string]any{
                            "input":          loc,
                            "geocoded":       coords,
                            "display_name":   display,
                            "zone_id":        zoneID,
                            "location_label": locLabel,
                            "type":           zType,
                            "source_url":     url,
                            "periods":        periods,
                        },
                    }}},
                })
            default:
                write(mcp.Response{ID: req.ID, Error: &mcp.ErrorObject{Code: -32601, Message: "unknown tool"}})
            }
        default:
            write(mcp.Response{ID: req.ID, Error: &mcp.ErrorObject{Code: -32601, Message: "unknown method"}})
        }
    }
}