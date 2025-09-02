package mcp

type Request struct {
    JsonRPC string         `json:"jsonrpc"`
    ID      any            `json:"id,omitempty"`
    Method  string         `json:"method"`
    Params  map[string]any `json:"params,omitempty"`
}

type Response struct {
    JsonRPC string       `json:"jsonrpc"`
    ID      any          `json:"id,omitempty"`
    Result  any          `json:"result,omitempty"`
    Error   *ErrorObject `json:"error,omitempty"`
}

type ErrorObject struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}

type Tool struct {
    Name        string         `json:"name"`
    Description string         `json:"description"`
    InputSchema map[string]any `json:"inputSchema"`
}

type ToolListResult struct {
    Tools []Tool `json:"tools"`
}

type ToolCallContent struct {
    Type string `json:"type"`
    Data any    `json:"data"`
}

type ToolCallResult struct {
    Content []ToolCallContent `json:"content"`
}