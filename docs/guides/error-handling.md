---
sidebar_position: 6
title: Error Handling
description: Handle API errors with core.APIError and errors.As.
---

# Error Handling

When the API returns a non-success status code (4xx or 5xx response), the SDK returns a `*core.APIError`. Use `errors.As` to inspect it:

```go
package main

import (
    "errors"
    "fmt"
    "log"
    "net/http"

    core "github.com/AgoraIO/agora-agents-go/v3/core"
)

func main() {
    resp, err := client.Sessions.Get(ctx, sessionID)
    if err != nil {
        var apiErr *core.APIError
        if errors.As(err, &apiErr) {
            fmt.Println("Status:", apiErr.StatusCode)
            fmt.Println("Message:", apiErr.Error())
            fmt.Println("Headers:", apiErr.Header)
        } else {
            log.Fatal(err)
        }
        return
    }
    _ = resp
}
```

## APIError Fields

| Field | Type | Description |
|-------|------|--------------|
| `StatusCode` | `int` | HTTP status code (e.g., 400, 404, 500) |
| `Header` | `http.Header` | Response headers |
| `Error()` | `string` | Combined status and message |

## Reason codes

The API explains most failures with a `reason`. Read it from `*platform.APIError`:

```go
var apiErr *platform.APIError
if errors.As(err, &apiErr) && apiErr.Reason == "TaskNotRunning" {
    // The agent isn't running: it's still starting or has already stopped.
}
```

Use `StatusCode` for broad retry behavior and `reason` for actionable user-facing remediation.

## Graceful 404 Handling

For operations like `Stop` where a 404 may indicate the agent was already stopped, check the status code:

```go
err := session.Stop(ctx)
if err != nil {
    var apiErr *core.APIError
    if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
        // Agent already stopped or never existed — treat as success
        return nil
    }
    return err
}
```

Use this for both the agentkit layer (e.g. `session.Start()`, `session.Stop()`) and direct client calls (`client.Sessions.Stop(...)`).

Errors from v3 also have a category: validation, configuration, connection, timeout or API. See [v3 errors](v3-preview.md#errors).
