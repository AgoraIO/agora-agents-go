package cn

import (
	"github.com/AgoraIO/agora-agents-go/v3/agentkit"
	"github.com/AgoraIO/agora-agents-go/v3/option"
)

type ClientOptions struct {
	AppID          string
	AppCertificate string
	Token          string
	// CustomerID and CustomerSecret select Basic authentication instead of Token.
	CustomerID     string
	CustomerSecret string
	// V3 sets the v3 base URL. The v3 API has no mainland China host yet, so
	// requests fail without one.
	V3 *agentkit.V3Options
}

type AgoraClient = agentkit.AgoraClient

func NewAgoraClient(opts ClientOptions) *AgoraClient {
	return agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
		Area:           option.AreaCN,
		AppID:          opts.AppID,
		AppCertificate: opts.AppCertificate,
		Token:          opts.Token,
		CustomerID:     opts.CustomerID,
		CustomerSecret: opts.CustomerSecret,
		V3:             opts.V3,
	})
}
