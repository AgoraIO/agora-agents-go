// Package client supports the original generated wire tests only.

package client

import (
	agentmanagement "github.com/AgoraIO/agora-agents-go/v3/agentmanagement"
	agents "github.com/AgoraIO/agora-agents-go/v3/agents"
	core "github.com/AgoraIO/agora-agents-go/v3/core"
	internal "github.com/AgoraIO/agora-agents-go/v3/internal"
	option "github.com/AgoraIO/agora-agents-go/v3/option"
	phonenumbers "github.com/AgoraIO/agora-agents-go/v3/phonenumbers"
	telephony "github.com/AgoraIO/agora-agents-go/v3/telephony"
)

type Client struct {
	Agents          *agents.Client
	AgentManagement *agentmanagement.Client
	Telephony       *telephony.Client
	PhoneNumbers    *phonenumbers.Client

	options *core.RequestOptions
	baseURL string
	caller  *internal.Caller
}

func NewClient(opts ...option.RequestOption) *Client {
	options := core.NewRequestOptions(opts...)
	return &Client{
		Agents:          agents.NewClient(options),
		AgentManagement: agentmanagement.NewClient(options),
		Telephony:       telephony.NewClient(options),
		PhoneNumbers:    phonenumbers.NewClient(options),
		options:         options,
		baseURL:         options.BaseURL,
		caller: internal.NewCaller(
			&internal.CallerParams{
				Client:      options.HTTPClient,
				MaxAttempts: options.MaxAttempts,
			},
		),
	}
}
