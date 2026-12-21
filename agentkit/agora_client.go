package agentkit

import (
	"context"
	"net/http"
	"strings"

	"github.com/AgoraIO/agora-agents-go/v3/core"
	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

// AuthMode represents the authentication mode for the Agora client.
type AuthMode string

const (
	// AuthModeAppCredentials uses AppID + AppCertificate to auto-generate a
	// short-lived ConvoAI token per API call — no Customer Secret required.
	AuthModeAppCredentials AuthMode = "app-credentials"
	// AuthModeToken uses a pre-built Agora token passed as the Authorization header.
	AuthModeToken AuthMode = "token"
	// AuthModeBasic uses a Customer ID and Customer Secret.
	AuthModeBasic AuthMode = "basic"
)

// AgoraClientOptions contains configuration for creating an AgoraClient.
type AgoraClientOptions struct {
	// Area is the region of the client. US, EU, AP and an unset area use the
	// global v3 host. The v3 API isn't available in the CN region yet, so with
	// CN every request fails unless V3.BaseURL is set. Defaults to US.
	Area option.Area
	// AppID is the Agora App ID, used as the path parameter and for token generation.
	AppID string
	// AppCertificate is used to sign tokens. Keep this value secret.
	AppCertificate string
	// Token is a pre-built raw Agora token for REST API authentication.
	// The SDK sets "Authorization: agora token=<Token>" automatically.
	Token string
	// CustomerID and CustomerSecret select Basic auth. Both are required and cannot be combined with Token.
	// AppCertificate may still be supplied to generate RTC transport tokens.
	CustomerID     string
	CustomerSecret string
	// HTTPClient overrides the transport used for requests.
	HTTPClient core.HTTPClient
	// V3 overrides the Platform API origin.
	V3 *V3Options
}

type V3Options struct {
	BaseURL string
}

// AgoraClient exposes the five project resources and shared authentication.
type AgoraClient struct {
	Area           option.Area
	Agents         *platform.AgentsClient
	Sessions       *platform.SessionsClient
	Secrets        *platform.SecretsClient
	Numbers        *platform.NumbersClient
	Campaigns      *platform.CampaignsClient
	appID          string
	appCertificate string
	AuthMode       AuthMode
	httpClient     core.HTTPClient
	// debugSessions returns a sessions client that prints each request.
	debugSessions func() *platform.SessionsClient
}

func (c *AgoraClient) AppID() string {
	return c.appID
}

func (c *AgoraClient) AppCertificate() string {
	return c.appCertificate
}

func (c *AgoraClient) IsAppCredentialsMode() bool {
	return c.AuthMode == AuthModeAppCredentials
}

func (c *AgoraClient) HTTPClient() core.HTTPClient {
	return c.httpClient
}

// NewAgoraClient creates a new AgoraClient with the given options.
//
// App credentials mode (recommended) — no Customer Secret needed:
//
//	c := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
//	    Area:           option.AreaUS,
//	    AppID:          "your-app-id",
//	    AppCertificate: "your-app-certificate",
//	})
//
// Token auth mode (pre-built token):
//
//	c := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
//	    Area:           option.AreaUS,
//	    AppID:          "your-app-id",
//	    AppCertificate: "your-app-certificate",
//	    Token:          "your-raw-token",
//	})
func NewAgoraClient(opts AgoraClientOptions) *AgoraClient {
	if opts.Area == option.AreaUnknown {
		opts.Area = option.AreaUS
	}
	reqOpts := []option.RequestOption{option.WithArea(opts.Area)}

	if (opts.CustomerID != "" || opts.CustomerSecret != "") && (strings.TrimSpace(opts.CustomerID) == "" || strings.TrimSpace(opts.CustomerSecret) == "") {
		panic("CustomerID and CustomerSecret must both be supplied")
	}
	if strings.Contains(opts.CustomerID, ":") {
		panic("CustomerID cannot contain a colon")
	}
	if opts.CustomerID != "" && opts.Token != "" {
		panic("Basic authentication and Token are mutually exclusive")
	}
	authMode := AuthModeAppCredentials
	if opts.CustomerID != "" {
		authMode = AuthModeBasic
		reqOpts = append(reqOpts, option.WithBasicAuth(opts.CustomerID, opts.CustomerSecret))
	}
	if opts.Token != "" {
		authMode = AuthModeToken
		reqOpts = append(reqOpts, option.WithToken(opts.Token))
	}

	explicitV3BaseURL := ""
	if opts.V3 != nil {
		explicitV3BaseURL = opts.V3.BaseURL
	}
	// A blank value falls back to the environment override, then to the area's host.
	reqOpts = append(reqOpts, option.WithBaseURL(explicitV3BaseURL))
	newV3Client := func(httpClient core.HTTPClient) *platform.Client {
		v3Opts := append([]option.RequestOption(nil), reqOpts...)
		if authMode == AuthModeAppCredentials && opts.AppCertificate != "" {
			if httpClient == nil {
				httpClient = http.DefaultClient
			}
			httpClient = &appCredentialsHTTPClient{transport: httpClient, appID: opts.AppID, appCertificate: opts.AppCertificate}
		}
		if httpClient != nil {
			v3Opts = append(v3Opts, option.WithHTTPClient(httpClient))
		}
		return platform.NewClient(opts.AppID, v3Opts...)
	}
	v3Client := newV3Client(opts.HTTPClient)
	return &AgoraClient{
		Area:           opts.Area,
		Agents:         v3Client.Agents,
		Sessions:       v3Client.Sessions,
		Secrets:        v3Client.Secrets,
		Numbers:        v3Client.Numbers,
		Campaigns:      v3Client.Campaigns,
		appID:          opts.AppID,
		appCertificate: opts.AppCertificate,
		AuthMode:       authMode,
		httpClient:     opts.HTTPClient,
		debugSessions: func() *platform.SessionsClient {
			httpClient := opts.HTTPClient
			if httpClient == nil {
				httpClient = http.DefaultClient
			}
			return newV3Client(&debugHTTPClient{inner: httpClient}).Sessions
		},
	}
}

// appCredentialsHTTPClient signs requests without an explicit token. Both
// legacy and preview resources share the existing ConvoAI token system.
type appCredentialsHTTPClient struct {
	transport             core.HTTPClient
	appID, appCertificate string
}

func (c *appCredentialsHTTPClient) Do(req *http.Request) (*http.Response, error) {
	for name, values := range req.Header {
		if strings.EqualFold(name, "Authorization") {
			for _, value := range values {
				if value != "" {
					return c.transport.Do(req)
				}
			}
		}
	}
	token, err := GenerateConvoAIToken(GenerateConvoAITokenOptions{AppID: c.appID, AppCertificate: c.appCertificate, ChannelName: "v3", UID: 0})
	if err != nil {
		return nil, err
	}
	clone := req.Clone(req.Context())
	if strings.HasPrefix(req.URL.Path, "/conversational-ai/v1/projects/") || strings.HasPrefix(req.URL.Path, "/v1/projects/") {
		token = `"` + token + `"`
	}
	clone.Header.Set("Authorization", "agora token="+token)
	return c.transport.Do(clone)
}

// StopAgent stops an agent by its ID without requiring an AgentSession reference.
//
// Use this when handling a stop request from your client app (e.g., an end-call
// button). Create a client with the same credentials used to start the agent and
// call this method.
//
// If the agent has already stopped (e.g., timed out or crashed) or is already
// stopping, StopAgent returns nil rather than an error. Stopping is
// asynchronous: retrieve the session to confirm that it has ended.
//
//	c := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
//	    Area:           option.AreaUS,
//	    AppID:          "your-app-id",
//	    AppCertificate: "your-app-certificate",
//	})
//	if err := c.StopAgent(ctx, agentID); err != nil {
//	    log.Printf("stop failed: %v", err)
//	}
func (c *AgoraClient) StopAgent(ctx context.Context, agentID string) error {
	_, err := c.Sessions.Stop(ctx, agentID)
	if err != nil {
		if _, settled := stopErrorStatus(err); settled {
			return nil
		}
		return err
	}
	return nil
}
