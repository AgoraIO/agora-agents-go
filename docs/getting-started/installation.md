---
sidebar_position: 1
title: Installation
description: Install the Agora Conversational AI Go SDK and configure your project.
---

# Installation

## Prerequisites

- **Go 1.21** or later

## Install

```sh
go get github.com/AgoraIO/agora-agents-go/v3@latest
```

## Import Paths

The SDK is organized into several packages. Import the ones you need:

Every import path starts with `github.com/AgoraIO/agora-agents-go/v3`.

```go
// Root package — type definitions, pointer helpers (Agora.String(), Agora.Bool(), etc.), environments
Agora "github.com/AgoraIO/agora-agents-go/v3"

// Platform client — low-level API access
"github.com/AgoraIO/agora-agents-go/v3/platform"

// Request options — authentication, base URL, retries, HTTP client
"github.com/AgoraIO/agora-agents-go/v3/option"

// Wrapper layer — Agent builder with functional options, session lifecycle
"github.com/AgoraIO/agora-agents-go/v3/agentkit"

// Vendor constructors — LLM, TTS, STT, MLLM, and Avatar vendors
"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
```

## Verify Installation

```go
package main

import (
    "fmt"

    "github.com/AgoraIO/agora-agents-go/v3/platform"
)

func main() {
    fmt.Println("Default API endpoint:", platform.ResolveBaseURL(""))
}
```

```sh
go run main.go
# Output: Default API endpoint: https://agents.api.agora.io
```

## Next Steps

- [Authentication](./authentication.md) — configure your credentials
- [Quick Start](./quick-start.md) — build your first conversational agent

## Migrating from a previous module path

From v2, replace `github.com/AgoraIO/agora-agents-go/v2` with `github.com/AgoraIO/agora-agents-go/v3` in all import paths, then run `go mod tidy`. Go treats the two major versions as separate modules, so one program can import both while you migrate. The AgentKit API also changed: see [Upgrade from v2](../guides/v3-preview.md#upgrade-from-v2).

From `github.com/AgoraIO-Conversational-AI/agent-server-sdk-go`, make the same replacement with that path.

For the full change list, see the [changelog](../../changelog.md).
