// Package client provides the low-level Platform resources.
package client

import (
	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

type Client = platform.Client

// NewClient shares transport settings. Bind a project with ForAppID before use.
func NewClient(opts ...option.RequestOption) *Client {
	return platform.NewClient("", opts...)
}
