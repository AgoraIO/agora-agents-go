package platform

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/AgoraIO/agora-agents-go/v3/core"
	"github.com/AgoraIO/agora-agents-go/v3/internal"
	"github.com/AgoraIO/agora-agents-go/v3/internal/preview"
	"github.com/AgoraIO/agora-agents-go/v3/option"
)

// Default v3 hosts by region. An empty host means that v3 isn't available there.
var regionHosts = struct{ global, cn string }{
	global: "https://agents.api.agora.io",
	cn:     "",
}

func defaultHost(area core.Area) string {
	if area == core.AreaCN {
		return regionHosts.cn
	}
	return regionHosts.global
}

// The production host serves the API at the root. Other gateways add a prefix.
const (
	productionPath = "/v1/projects/"
	gatewayPath    = "/conversational-ai/v1/projects/"
)

type Client struct {
	Agents    *AgentsClient
	Secrets   *SecretsClient
	Numbers   *NumbersClient
	Sessions  *SessionsClient
	Campaigns *CampaignsClient
	shared    *transport
}
type transport struct {
	appID       string
	baseURL     string
	versionPath string
	originErr   error
	options     *core.RequestOptions
	caller      *internal.Caller
}

func (t *transport) forLatestRead() *transport {
	clone := *t
	options := *t.options
	options.HTTPHeader = t.options.HTTPHeader.Clone()
	for name := range options.HTTPHeader {
		if strings.EqualFold(name, "If-Match") || strings.EqualFold(name, "If-None-Match") || strings.EqualFold(name, "Idempotency-Key") {
			delete(options.HTTPHeader, name)
		}
	}
	clone.options = &options
	return &clone
}

// ResolveBaseURL returns the v3 API origin to use: explicit when it is nonblank,
// otherwise AGORA_AGENTS_V3_BASE_URL when it is nonblank, otherwise the
// global production origin. Surrounding whitespace is ignored, so a blank value (for
// example `AGORA_AGENTS_V3_BASE_URL=` in a .env file) means "unset".
func ResolveBaseURL(explicit string) string {
	return resolveBaseURL(explicit, core.AreaUnknown)
}

// resolveBaseURL returns "" when nothing is configured and the area has no v3 host.
func resolveBaseURL(explicit string, area core.Area) string {
	if value := strings.TrimSpace(explicit); value != "" {
		return value
	}
	if value := strings.TrimSpace(os.Getenv("AGORA_AGENTS_V3_BASE_URL")); value != "" {
		return value
	}
	return defaultHost(area)
}

func isProductionHost(hostname string) bool {
	for _, host := range []string{regionHosts.global, regionHosts.cn} {
		if host != "" && strings.TrimPrefix(host, "https://") == hostname {
			return true
		}
	}
	return false
}

// NewClient takes the project App ID and standard SDK request options.
// Base URL overrides are origins; the v3 project path is appended by this client.
// Without one, option.WithArea selects the host. The CN region has none yet, so
// every operation returns a ConfigurationError there.
func NewClient(appID string, opts ...option.RequestOption) *Client {
	o := core.NewRequestOptions(opts...)
	if raw, ok := strings.CutPrefix(o.Authorization, "agora token="); ok && raw != "" && !strings.HasPrefix(raw, `"`) {
		o.Authorization = `agora token="` + raw + `"`
	}
	base := strings.TrimRight(resolveBaseURL(o.ExplicitBaseURL, o.Area), "/")
	parsedBase, parseErr := url.Parse(base)
	var originErr error
	if base == "" {
		originErr = &ConfigurationError{Message: "The v3 API supports global regions only, so AreaCN isn't available yet. Use SDK v2.21, or set a v3 base URL."}
	} else if parseErr != nil || parsedBase == nil || (parsedBase.Scheme != "http" && parsedBase.Scheme != "https") || parsedBase.Host == "" || (parsedBase.Path != "" && parsedBase.Path != "/") || parsedBase.RawQuery != "" || parsedBase.ForceQuery || parsedBase.Fragment != "" || strings.Contains(base, "#") || parsedBase.User != nil {
		originErr = &ConfigurationError{Message: "v3: base URL must be an http(s) origin without credentials, path, query, or fragment"}
	}
	versionPath := gatewayPath
	if parsedBase != nil && isProductionHost(parsedBase.Hostname()) {
		versionPath = productionPath
	}
	t := &transport{versionPath: versionPath, appID: appID, baseURL: base, originErr: originErr, options: o, caller: internal.NewCaller(&internal.CallerParams{Client: o.HTTPClient, MaxAttempts: o.MaxAttempts})}
	return &Client{Agents: &AgentsClient{t}, Secrets: &SecretsClient{t}, Numbers: &NumbersClient{t}, Sessions: &SessionsClient{t}, Campaigns: &CampaignsClient{t}, shared: t}
}

// ForAppID binds a project to a low-level client created without one.
func (c *Client) ForAppID(appID string) *Client {
	t := *c.shared
	t.appID = appID
	return &Client{Agents: &AgentsClient{&t}, Secrets: &SecretsClient{&t}, Numbers: &NumbersClient{&t}, Sessions: &SessionsClient{&t}, Campaigns: &CampaignsClient{&t}, shared: &t}
}

func segment(s, label string) (string, error) {
	if strings.TrimSpace(s) == "" {
		return "", invalidf("v3: %s is required", label)
	}
	if s == "." || s == ".." {
		return "", invalidf("v3: %s must not be a dot path segment", label)
	}
	return url.PathEscape(s), nil
}
func (t *transport) path(resource string, ids ...string) (string, error) {
	a, err := segment(t.appID, "appID")
	if err != nil {
		// The App ID is bound when the client is created, so a bad one is a
		// client configuration problem rather than a bad request.
		return "", &ConfigurationError{Message: err.(*ValidationError).Message}
	}
	u := t.baseURL + t.versionPath + a + "/" + resource
	for _, id := range ids {
		p, e := segment(id, "resource ID")
		if e != nil {
			return "", e
		}
		u += "/" + p
	}
	return u, nil
}
func (t *transport) call(ctx context.Context, method, path string, query url.Values, body, output any, headers http.Header, maxAttempts uint) (Response[any], error) {
	if t.originErr != nil {
		return Response[any]{}, t.originErr
	}
	if path == "" {
		return Response[any]{}, invalid("v3: empty endpoint")
	}
	base := t.options.ToHeader()
	base = internal.MergeHeaders(base, headers)
	if !strings.HasPrefix(strings.ToLower(base.Get("Authorization")), "basic ") {
		resource := strings.TrimPrefix(path, t.baseURL+t.versionPath+url.PathEscape(t.appID)+"/")
		resource, _, _ = strings.Cut(resource, "/")
		pstn := resource == "numbers" || resource == "campaigns"
		switch request := body.(type) {
		case SessionStartRequest:
			pstn = request.Transport.Type == "telephony"
		case SessionStartEphemeralRequest:
			pstn = request.Transport.Type == "telephony"
		}
		if pstn {
			return Response[any]{}, &ConfigurationError{Message: "PSTN operations require Basic authentication. Keep AppID and configure CustomerID and CustomerSecret from Agora Console RESTful API keys. An App Certificate or token alone cannot be used."}
		}
	}
	if err := core.ValidatePublicAuthorization(base); err != nil {
		return Response[any]{}, &ConfigurationError{Message: "v3: invalid authorization", Err: err}
	}
	if hasHeader(base, "Idempotency-Key") {
		for name, values := range base {
			if !strings.EqualFold(name, "Idempotency-Key") {
				continue
			}
			for _, value := range values {
				if err := validateIdempotencyKey(value); err != nil {
					return Response[any]{}, err
				}
			}
		}
	}
	if method == http.MethodPost && (strings.HasSuffix(path, "/agents") || strings.HasSuffix(path, "/numbers")) && hasHeader(base, "Idempotency-Key") {
		return Response[any]{}, invalid("v3: Idempotency-Key is not supported for agent or number creation")
	}
	for name := range base {
		lower := strings.ToLower(name)
		if strings.HasPrefix(lower, "x-studio-") || lower == "x-consumer-username" {
			return Response[any]{}, invalidf("v3: internal header %q is not supported", name)
		}
	}
	if request, ok := body.(SessionStartEphemeralRequest); ok {
		preview.SetHeader(base, request.Agent.Pipeline)
	}
	if body != nil {
		base.Set("Content-Type", "application/json")
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	if method != http.MethodGet {
		maxAttempts = 1
	}
	request := body
	if body != nil {
		request = &body
	} // the shared caller expects a nil-able request value
	// The caller copies the body into an io.Writer without decoding it, so a
	// read failure stays a connection error while an undecodable 2xx body is
	// reported as an API contract violation with its status and headers.
	var received bytes.Buffer
	raw, err := t.caller.Call(ctx, &internal.CallParams{URL: path, Method: method, Headers: base, Request: request, Response: &received, ResponseIsOptional: true, MaxAttempts: maxAttempts, Client: t.options.HTTPClient})
	if err != nil {
		return Response[any]{}, classifyCallError(err)
	}
	out := Response[any]{Body: output, Header: raw.Header.Clone(), ETag: raw.Header.Get("ETag"), RequestID: raw.Header.Get("Agora-Request-Id"), StatusCode: raw.StatusCode, raw: received.Bytes()}
	if output != nil {
		if received.Len() == 0 {
			return Response[any]{}, ContractViolation(&out, fmt.Errorf("expected a %T response, but the server responded with nothing", output))
		}
		if err := json.NewDecoder(bytes.NewReader(received.Bytes())).Decode(output); err != nil {
			return Response[any]{}, ContractViolation(&out, fmt.Errorf("response body cannot be decoded: %w", err))
		}
	}
	return out, nil
}

// latest returns the body and ETag of a reload after a 412. A reload without
// an ETag cannot be used for the next conditional write.
func latest[T any](r *Response[T]) (any, string, error) {
	if strings.TrimSpace(r.ETag) == "" {
		return nil, "", ContractViolation(r, errors.New("response has no ETag"))
	}
	return r.Body, r.ETag, nil
}

func validateIdempotencyKey(value string) error {
	if len(value) < 1 || len(value) > 256 {
		return invalid("v3: Idempotency-Key must contain 1-256 printable ASCII characters")
	}
	for _, char := range value {
		if char < 0x21 || char > 0x7e {
			return invalid("v3: Idempotency-Key must contain 1-256 printable ASCII characters")
		}
	}
	return nil
}

func hasHeader(headers http.Header, target string) bool {
	for name := range headers {
		if strings.EqualFold(name, target) {
			return true
		}
	}
	return false
}

func listQuery(o ListOptions) url.Values {
	q := url.Values{}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Order != "" {
		q.Set("order", o.Order)
	}
	return q
}
func etagHeader(v string) http.Header {
	h := http.Header{}
	if v != "" {
		h.Set("If-Match", v)
	}
	return h
}
func requiredETag(v string) error {
	if strings.TrimSpace(v) == "" {
		return invalid("v3: If-Match ETag is required")
	}
	return nil
}
func response[T any](r Response[any], body T) *Response[T] {
	return &Response[T]{Body: body, Header: r.Header.Clone(), ETag: r.ETag, RequestID: r.RequestID, StatusCode: r.StatusCode, raw: r.raw}
}

type AgentsClient struct{ t *transport }

func (c *AgentsClient) Create(ctx context.Context, body AgentCreate) (*Response[Agent], error) {
	if err := validateCreatePipeline(body.Pipeline, true); err != nil {
		return nil, err
	}
	p, e := c.t.path("agents")
	if e != nil {
		return nil, e
	}
	var out Agent
	// Agent create does not declare Idempotency-Key in the public contract.
	r, e := c.t.call(ctx, http.MethodPost, p, nil, body, &out, nil, 1)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}
func (c *AgentsClient) List(ctx context.Context, opts ListOptions) (*Response[Page[AgentListItem]], error) {
	p, e := c.t.path("agents")
	if e != nil {
		return nil, e
	}
	var out Page[AgentListItem]
	r, e := c.t.call(ctx, http.MethodGet, p, listQuery(opts), nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}
func (c *AgentsClient) Get(ctx context.Context, id string) (*Response[Agent], error) {
	p, e := c.t.path("agents", id)
	if e != nil {
		return nil, e
	}
	var out Agent
	r, e := c.t.call(ctx, http.MethodGet, p, nil, nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}
func (c *AgentsClient) Update(ctx context.Context, id, ifMatch string, patch AgentPatch) (*Response[Agent], error) {
	if err := validateSavedPipelinePatchMap(patch); err != nil {
		return nil, err
	}
	if e := requiredETag(ifMatch); e != nil {
		return nil, e
	}
	p, e := c.t.path("agents", id)
	if e != nil {
		return nil, e
	}
	var out Agent
	r, e := c.t.call(ctx, http.MethodPatch, p, nil, patch, &out, etagHeader(ifMatch), 0)
	if e != nil {
		return nil, precondition(ctx, e, func(ctx context.Context) (any, string, error) {
			r, err := (&AgentsClient{t: c.t.forLatestRead()}).Get(ctx, id)
			if err != nil {
				return nil, "", err
			}
			return latest(r)
		})
	}
	return response(r, out), nil
}
func (c *AgentsClient) Delete(ctx context.Context, id string) (*Response[Deleted], error) {
	p, e := c.t.path("agents", id)
	if e != nil {
		return nil, e
	}
	var out Deleted
	r, e := c.t.call(ctx, http.MethodDelete, p, nil, nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}

type SecretsClient struct{ t *transport }

func validateSecretName(value string) error {
	if len(value) < 1 || len(value) > 64 {
		return invalid("v3: secret set/key names must be 1-64 ASCII letters, digits, or underscores")
	}
	for _, char := range value {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '_') {
			return invalid("v3: secret set/key names must be 1-64 ASCII letters, digits, or underscores")
		}
	}
	return nil
}

func validateSecretMap(values map[string]string) error {
	if len(values) == 0 {
		return invalid("v3: secret map must contain at least one key")
	}
	if err := validateSecretMapKeys(values); err != nil {
		return err
	}
	for key, value := range values {
		if value == "" {
			return invalidf("v3: secret value for key %q must not be empty", key)
		}
	}
	return nil
}

func validateSecretMapKeys[T any](values map[string]T) error {
	for key := range values {
		if err := validateSecretName(key); err != nil {
			return &ValidationError{Message: fmt.Sprintf("v3: invalid secret key %q", key), Err: err}
		}
	}
	return nil
}

func validateSecretUpdateKeys(values map[string]*string) error {
	for key, value := range values {
		if err := validateSecretName(key); err == nil {
			continue
		}
		if value == nil && validLegacySecretKey(key) {
			continue
		}
		return invalidf("v3: secret update key %q must use ASCII letters, digits, or underscores; legacy hyphenated keys may only be deleted with null", key)
	}
	return nil
}

func validLegacySecretKey(value string) bool {
	if len(value) < 1 || len(value) > 64 || !strings.Contains(value, "-") {
		return false
	}
	for _, char := range value {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '_' || char == '-') {
			return false
		}
	}
	return true
}

func (c *SecretsClient) Create(ctx context.Context, body SecretCreate, idempotencyKey string) (*Response[SecretSet], error) {
	var headers http.Header
	if idempotencyKey != "" {
		if err := validateIdempotencyKey(idempotencyKey); err != nil {
			return nil, err
		}
		headers = http.Header{"Idempotency-Key": []string{idempotencyKey}}
	}
	if err := validateSecretName(body.Name); err != nil {
		return nil, err
	}
	if err := validateSecretMap(body.Secrets); err != nil {
		return nil, err
	}
	p, e := c.t.path("secrets")
	if e != nil {
		return nil, e
	}
	var out SecretSet
	r, e := c.t.call(ctx, http.MethodPost, p, nil, body, &out, headers, 1)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}
func (c *SecretsClient) List(ctx context.Context, opts ListOptions) (*Response[Page[SecretSet]], error) {
	p, e := c.t.path("secrets")
	if e != nil {
		return nil, e
	}
	var out Page[SecretSet]
	r, e := c.t.call(ctx, http.MethodGet, p, listQuery(opts), nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}
func (c *SecretsClient) Get(ctx context.Context, name string) (*Response[SecretSet], error) {
	if e := validateSecretName(name); e != nil {
		return nil, e
	}
	p, e := c.t.path("secrets", name)
	if e != nil {
		return nil, e
	}
	var out SecretSet
	r, e := c.t.call(ctx, http.MethodGet, p, nil, nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}
func (c *SecretsClient) Update(ctx context.Context, name, ifMatch string, body SecretUpdate) (*Response[SecretSet], error) {
	if err := validateSecretName(name); err != nil {
		return nil, err
	}
	if len(body.Secrets) == 0 {
		return nil, invalid("v3: secret update requires at least one key")
	}
	if err := validateSecretUpdateKeys(body.Secrets); err != nil {
		return nil, err
	}
	p, e := c.t.path("secrets", name)
	if e != nil {
		return nil, e
	}
	var out SecretSet
	r, e := c.t.call(ctx, http.MethodPatch, p, nil, body, &out, etagHeader(ifMatch), 0)
	if e != nil {
		return nil, precondition(ctx, e, func(ctx context.Context) (any, string, error) {
			r, err := (&SecretsClient{t: c.t.forLatestRead()}).Get(ctx, name)
			if err != nil {
				return nil, "", err
			}
			return latest(r)
		})
	}
	return response(r, out), nil
}
func (c *SecretsClient) Replace(ctx context.Context, name, ifMatch string, body SecretReplace) (*Response[SecretSet], error) {
	if err := validateSecretName(name); err != nil {
		return nil, err
	}
	if err := validateSecretMap(body.Secrets); err != nil {
		return nil, err
	}
	if e := requiredETag(ifMatch); e != nil {
		return nil, e
	}
	p, e := c.t.path("secrets", name)
	if e != nil {
		return nil, e
	}
	var out SecretSet
	r, e := c.t.call(ctx, http.MethodPut, p, nil, body, &out, etagHeader(ifMatch), 0)
	if e != nil {
		return nil, precondition(ctx, e, func(ctx context.Context) (any, string, error) {
			r, err := (&SecretsClient{t: c.t.forLatestRead()}).Get(ctx, name)
			if err != nil {
				return nil, "", err
			}
			return latest(r)
		})
	}
	return response(r, out), nil
}
func (c *SecretsClient) Delete(ctx context.Context, name, ifMatch string) (*Response[Deleted], error) {
	if err := validateSecretName(name); err != nil {
		return nil, err
	}
	if e := requiredETag(ifMatch); e != nil {
		return nil, e
	}
	p, e := c.t.path("secrets", name)
	if e != nil {
		return nil, e
	}
	var out Deleted
	r, e := c.t.call(ctx, http.MethodDelete, p, nil, nil, &out, etagHeader(ifMatch), 0)
	if e != nil {
		return nil, precondition(ctx, e, func(ctx context.Context) (any, string, error) {
			r, err := (&SecretsClient{t: c.t.forLatestRead()}).Get(ctx, name)
			if err != nil {
				return nil, "", err
			}
			return latest(r)
		})
	}
	return response(r, out), nil
}
func (c *SecretsClient) SetKey(ctx context.Context, name, key string, body SecretKeyWrite, opts SecretKeyOptions) (*Response[SecretKey], error) {
	if err := validateSecretName(name); err != nil {
		return nil, err
	}
	if err := validateSecretName(key); err != nil {
		return nil, &ValidationError{Message: "v3: invalid secret key", Err: err}
	}
	if body.Value == "" {
		return nil, invalid("v3: secret key value must not be empty")
	}
	p, e := c.t.path("secrets", name, "keys", key)
	if e != nil {
		return nil, e
	}
	var out SecretKey
	h := etagHeader(opts.IfMatch)
	if opts.IfNoneMatch != "" {
		h.Set("If-None-Match", opts.IfNoneMatch)
	}
	r, e := c.t.call(ctx, http.MethodPut, p, nil, body, &out, h, 0)
	if e != nil {
		return nil, precondition(ctx, e, func(ctx context.Context) (any, string, error) {
			r, err := (&SecretsClient{t: c.t.forLatestRead()}).Get(ctx, name)
			if err != nil {
				return nil, "", err
			}
			return latest(r)
		})
	}
	return response(r, out), nil
}
func (c *SecretsClient) DeleteKey(ctx context.Context, name, key, ifMatch string) (*Response[Deleted], error) {
	if err := validateSecretName(name); err != nil {
		return nil, err
	}
	if err := validateSecretName(key); err != nil {
		return nil, &ValidationError{Message: "v3: invalid secret key", Err: err}
	}
	p, e := c.t.path("secrets", name, "keys", key)
	if e != nil {
		return nil, e
	}
	var out Deleted
	r, e := c.t.call(ctx, http.MethodDelete, p, nil, nil, &out, etagHeader(ifMatch), 0)
	if e != nil {
		return nil, precondition(ctx, e, func(ctx context.Context) (any, string, error) {
			r, err := (&SecretsClient{t: c.t.forLatestRead()}).Get(ctx, name)
			if err != nil {
				return nil, "", err
			}
			return latest(r)
		})
	}
	return response(r, out), nil
}

type NumbersClient struct{ t *transport }

func (c *NumbersClient) Create(ctx context.Context, body NumberCreate, idempotencyKey string) (*Response[Number], error) {
	if idempotencyKey != "" {
		return nil, invalid("v3: idempotency keys are not supported for number creation")
	}
	p, e := c.t.path("numbers")
	if e != nil {
		return nil, e
	}
	var out Number
	r, e := c.t.call(ctx, http.MethodPost, p, nil, body, &out, nil, 1)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}
func (c *NumbersClient) List(ctx context.Context, opts ListOptions) (*Response[Page[NumberListItem]], error) {
	p, e := c.t.path("numbers")
	if e != nil {
		return nil, e
	}
	var out Page[NumberListItem]
	r, e := c.t.call(ctx, http.MethodGet, p, listQuery(opts), nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}
func (c *NumbersClient) Get(ctx context.Context, id string) (*Response[Number], error) {
	p, e := c.t.path("numbers", id)
	if e != nil {
		return nil, e
	}
	var out Number
	r, e := c.t.call(ctx, http.MethodGet, p, nil, nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}
func (c *NumbersClient) Update(ctx context.Context, id, ifMatch string, patch NumberPatch) (*Response[Number], error) {
	if e := requiredETag(ifMatch); e != nil {
		return nil, e
	}
	p, e := c.t.path("numbers", id)
	if e != nil {
		return nil, e
	}
	var out Number
	r, e := c.t.call(ctx, http.MethodPatch, p, nil, patch, &out, etagHeader(ifMatch), 0)
	if e != nil {
		return nil, precondition(ctx, e, func(ctx context.Context) (any, string, error) {
			r, err := (&NumbersClient{t: c.t.forLatestRead()}).Get(ctx, id)
			if err != nil {
				return nil, "", err
			}
			return latest(r)
		})
	}
	return response(r, out), nil
}
func (c *NumbersClient) Delete(ctx context.Context, id string) (*Response[Deleted], error) {
	p, e := c.t.path("numbers", id)
	if e != nil {
		return nil, e
	}
	var out Deleted
	r, e := c.t.call(ctx, http.MethodDelete, p, nil, nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	return response(r, out), nil
}

type SessionsClient struct{ t *transport }

func (c *SessionsClient) List(ctx context.Context, opts SessionListOptions) (*Response[Page[Session]], error) {
	if opts.Order != "" {
		return nil, invalid("v3: order query parameter is not supported for listing sessions")
	}
	if opts.Status != "" && len(opts.Statuses) > 0 {
		return nil, invalid("v3: specify either Status or Statuses, not both")
	}
	if opts.StartedAfter != nil && *opts.StartedAfter < 0 {
		return nil, invalid("v3: started_after must be non-negative")
	}
	if opts.StartedBefore != nil && *opts.StartedBefore < 0 {
		return nil, invalid("v3: started_before must be non-negative")
	}
	statusFilter, err := formatSessionStatusFilter(opts.Status, opts.Statuses)
	if err != nil {
		return nil, err
	}
	p, e := c.t.path("sessions")
	if e != nil {
		return nil, e
	}
	var out Page[Session]
	q := url.Values{}
	if opts.Limit > 0 {
		q.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Cursor != "" {
		q.Set("cursor", opts.Cursor)
	}
	if opts.Channel != "" {
		q.Set("channel", opts.Channel)
	}
	if statusFilter != "" {
		q.Set("status", statusFilter)
	}
	if opts.StartedAfter != nil {
		q.Set("started_after", strconv.FormatInt(*opts.StartedAfter, 10))
	}
	if opts.StartedBefore != nil {
		q.Set("started_before", strconv.FormatInt(*opts.StartedBefore, 10))
	}
	r, e := c.t.call(ctx, http.MethodGet, p, q, nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	for i := range out.Data.List {
		normalizeSessionResponse(&out.Data.List[i])
	}
	return response(r, out), nil
}

func formatSessionStatusFilter(single string, list []string) (string, error) {
	var raw []string
	if single != "" {
		raw = strings.Split(single, ",")
	} else if len(list) > 0 {
		raw = list
	} else {
		return "", nil
	}
	normalized := make([]string, 0, len(raw))
	for _, token := range raw {
		value := strings.ToLower(strings.TrimSpace(token))
		switch value {
		case SessionStatusIdle, SessionStatusStarting, SessionStatusRunning, SessionStatusStopping, SessionStatusStopped, SessionStatusFailed:
			normalized = append(normalized, value)
		default:
			return "", invalidf("v3: invalid session status filter %q", token)
		}
	}
	return strings.Join(normalized, ","), nil
}
func (c *SessionsClient) Get(ctx context.Context, id string) (*Response[Session], error) {
	p, e := c.t.path("sessions", id)
	if e != nil {
		return nil, e
	}
	var out Session
	r, e := c.t.call(ctx, http.MethodGet, p, nil, nil, &out, nil, 0)
	if e != nil {
		return nil, e
	}
	normalizeSessionResponse(&out)
	return response(r, out), nil
}

// Update applies the session's limited runtime patch. Params are full
// replacements when included; credentials and provider selection cannot change.
func (c *SessionsClient) Update(ctx context.Context, id string, patch SessionPatch) (*Response[Session], error) {
	if patch.Transport != nil && strings.TrimSpace(patch.Transport.Token) == "" {
		return nil, invalid("v3: session update token must be non-empty")
	}
	if patch.Agent != nil && patch.Agent.Overrides != nil && patch.Agent.Overrides.Pipeline != nil {
		pipeline := patch.Agent.Overrides.Pipeline
		if m := pipeline.MLLM; m != nil {
			if pipeline.LLM != nil {
				return nil, invalid("v3: choose either llm or mllm")
			}
			if m.Params != nil {
				for k := range *m.Params {
					switch strings.ToLower(k) {
					case "model", "api_key", "credential", "adc_credentials_string", "location", "project_id", "translate_to", "echo_target_language", "http_options", "url", "base_url", "api_base_url", "endpoint", "uri", "ws_url":
						return nil, invalid("v3: immutable realtime parameter")
					}
				}
			}
		}
		if module := pipeline.LLM; module != nil {
			for key := range module.Params {
				switch strings.ToLower(key) {
				case "url", "base_url", "api_base_url", "endpoint", "uri", "ws_url":
					return nil, invalidf("v3: session update cannot change provider endpoint through params.%s", key)
				}
			}
		}
	}
	p, err := c.t.path("sessions", id)
	if err != nil {
		return nil, err
	}
	var out Session
	raw, err := c.t.call(ctx, http.MethodPatch, p, nil, patch, &out, nil, 1)
	if err != nil {
		return nil, err
	}
	normalizeSessionResponse(&out)
	return response(raw, out), nil
}

// Start creates a running session from a saved agent configuration.
func (c *SessionsClient) Start(ctx context.Context, body SessionStartRequest, opts ...SessionWriteOptions) (*Response[Session], error) {
	if len(opts) > 1 {
		return nil, invalid("v3: at most one session write options value is accepted")
	}
	headers, err := c.sessionWriteHeaders(opts)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.AgentID) == "" {
		return nil, invalid("v3: agentID is required")
	}
	if err := validateSessionTransport(body.Transport); err != nil {
		return nil, err
	}
	if err := validateSessionLifecycle(body.Lifecycle); err != nil {
		return nil, err
	}
	if err := validateDataPolicy(body.DataPolicy); err != nil {
		return nil, err
	}
	if err := validateSessionValues(body.Values); err != nil {
		return nil, err
	}
	p, err := c.t.path("sessions")
	if err != nil {
		return nil, err
	}
	var out Session
	r, err := c.t.call(ctx, http.MethodPost, p, nil, body, &out, headers, 0)
	if err != nil {
		return nil, err
	}
	normalizeSessionResponse(&out)
	return response(r, out), nil
}

// StartEphemeral creates a running session from an inline, unsaved agent. If the
// pipeline uses an early access provider, the request includes its agora-feature
// header.
func (c *SessionsClient) StartEphemeral(ctx context.Context, body SessionStartEphemeralRequest, opts ...SessionWriteOptions) (*Response[Session], error) {
	if err := validateCreatePipeline(body.Agent.Pipeline, false); err != nil {
		return nil, err
	}
	if len(opts) > 1 {
		return nil, invalid("v3: at most one session write options value is accepted")
	}
	headers, err := c.sessionWriteHeaders(opts)
	if err != nil {
		return nil, err
	}
	if err := validateSessionTransport(body.Transport); err != nil {
		return nil, err
	}
	if err := validateSessionLifecycle(body.Lifecycle); err != nil {
		return nil, err
	}
	if err := validateDataPolicy(body.DataPolicy); err != nil {
		return nil, err
	}
	if err := validateSessionValues(body.Values); err != nil {
		return nil, err
	}
	p, err := c.t.path("sessions", "ephemeral")
	if err != nil {
		return nil, err
	}
	var out Session
	r, err := c.t.call(ctx, http.MethodPost, p, nil, body, &out, headers, 0)
	if err != nil {
		return nil, err
	}
	normalizeSessionResponse(&out)
	return response(r, out), nil
}

func (c *SessionsClient) sessionWriteHeaders(opts []SessionWriteOptions) (http.Header, error) {
	h := http.Header{}
	if len(opts) > 0 && opts[0].ConvoAIToken != "" && c.t.options.ToHeader().Get("Authorization") == "" {
		h.Set("Authorization", `agora token="`+opts[0].ConvoAIToken+`"`)
	}
	if len(opts) > 0 && opts[0].IdempotencyKey != "" {
		key := opts[0].IdempotencyKey
		if err := validateIdempotencyKey(key); err != nil {
			return nil, err
		}
		h.Set("Idempotency-Key", key)
	}
	return h, nil
}

func normalizeSessionResponse(session *Session) {
	if session == nil {
		return
	}
	session.Status = strings.ToLower(session.Status)
	if session.CreateTS == 0 && len(session.CreatedAt) > 0 {
		_ = json.Unmarshal(session.CreatedAt, &session.CreateTS)
	}
}

// Stop requests an asynchronous stop. Check Get for the terminal status.
func (c *SessionsClient) Stop(ctx context.Context, id string) (*Response[Session], error) {
	p, err := c.t.path("sessions", id)
	if err != nil {
		return nil, err
	}
	var out Session
	r, err := c.t.call(ctx, http.MethodPost, p+":stop", nil, nil, &out, nil, 1)
	if err != nil {
		return nil, err
	}
	normalizeSessionResponse(&out)
	return response(r, out), nil
}

// Speak dispatches literal text for the agent to speak without invoking the LLM.
// Not supported for realtime pipelines.
func (c *SessionsClient) Speak(ctx context.Context, id string, body SpeakActionRequest) (*Response[SessionActionReceipt], error) {
	if strings.TrimSpace(body.Text) == "" {
		return nil, invalid("v3: speak text must not be blank")
	}
	if len(body.Text) > 512 {
		return nil, invalid("v3: speak text must not exceed 512 UTF-8 bytes")
	}
	if body.IfBusy != "" && body.IfBusy != ActionIfBusyInterrupt && body.IfBusy != ActionIfBusyQueue && body.IfBusy != ActionIfBusyDrop {
		return nil, invalidf("v3: invalid speak if_busy policy %q", body.IfBusy)
	}
	if body.Interruption != "" && body.Interruption != ActionInterruptionInherit && body.Interruption != ActionInterruptionOff {
		return nil, invalidf("v3: invalid speak interruption policy %q", body.Interruption)
	}
	p, err := c.t.path("sessions", id)
	if err != nil {
		return nil, err
	}
	var out SessionActionReceipt
	r, err := c.t.call(ctx, http.MethodPost, p+":speak", nil, body, &out, nil, 1)
	if err != nil {
		return nil, err
	}
	return response(r, out), nil
}

// Inject submits a single user message to the running conversation and generates a reply.
func (c *SessionsClient) Inject(ctx context.Context, id string, body InjectActionRequest) (*Response[SessionActionReceipt], error) {
	if len(body.Messages) != 1 {
		return nil, invalid("v3: inject requires exactly one user message")
	}
	if body.Messages[0].Role != "user" {
		return nil, invalidf("v3: inject message role must be user, got %q", body.Messages[0].Role)
	}
	if strings.TrimSpace(body.Messages[0].Content) == "" {
		return nil, invalid("v3: inject message content must not be blank")
	}
	if err := validateInjectIfBusy(body.IfBusy); err != nil {
		return nil, err
	}
	if body.Interruption != "" && body.Interruption != ActionInterruptionInherit && body.Interruption != ActionInterruptionOff {
		return nil, invalidf("v3: invalid inject interruption policy %q", body.Interruption)
	}
	p, err := c.t.path("sessions", id)
	if err != nil {
		return nil, err
	}
	var out SessionActionReceipt
	r, err := c.t.call(ctx, http.MethodPost, p+":inject", nil, body, &out, nil, 1)
	if err != nil {
		return nil, err
	}
	return response(r, out), nil
}

func validateInjectIfBusy(value any) error {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case string:
		if v == "" || v == ActionIfBusyInterrupt || v == ActionIfBusyQueue || v == ActionIfBusyDrop {
			return nil
		}
		return invalidf("v3: invalid inject if_busy value %q", v)
	case InjectBusyPolicy:
		return validateInjectBusyPolicy(v)
	case *InjectBusyPolicy:
		if v == nil {
			return nil
		}
		return validateInjectBusyPolicy(*v)
	case map[string]any:
		var policy InjectBusyPolicy
		for k, item := range v {
			s, ok := item.(string)
			if !ok {
				return invalidf("v3: inject if_busy.%s must be a string", k)
			}
			switch k {
			case "listening":
				policy.Listening = s
			case "thinking":
				policy.Thinking = s
			case "speaking":
				policy.Speaking = s
			default:
				return invalidf("v3: unsupported inject if_busy key %q", k)
			}
		}
		return validateInjectBusyPolicy(policy)
	default:
		return invalid("v3: inject if_busy must be a string or InjectBusyPolicy")
	}
}

func validateInjectBusyPolicy(p InjectBusyPolicy) error {
	if p.Listening != "" && p.Listening != ActionIfBusyInterrupt && p.Listening != ActionIfBusyQueue && p.Listening != ActionIfBusyDrop && p.Listening != ActionIfBusyMerge {
		return invalidf("v3: invalid inject if_busy.listening %q", p.Listening)
	}
	if p.Thinking != "" && p.Thinking != ActionIfBusyInterrupt && p.Thinking != ActionIfBusyQueue && p.Thinking != ActionIfBusyDrop {
		return invalidf("v3: invalid inject if_busy.thinking %q", p.Thinking)
	}
	if p.Speaking != "" && p.Speaking != ActionIfBusyInterrupt && p.Speaking != ActionIfBusyQueue && p.Speaking != ActionIfBusyDrop {
		return invalidf("v3: invalid inject if_busy.speaking %q", p.Speaking)
	}
	return nil
}

// Interrupt immediately stops current speech or response generation without ending the session.
func (c *SessionsClient) Interrupt(ctx context.Context, id string) (*Response[SessionActionReceipt], error) {
	p, err := c.t.path("sessions", id)
	if err != nil {
		return nil, err
	}
	var out SessionActionReceipt
	r, err := c.t.call(ctx, http.MethodPost, p+":interrupt", nil, nil, &out, nil, 1)
	if err != nil {
		return nil, err
	}
	return response(r, out), nil
}

// History reads the session's user and assistant messages via
// GET .../sessions/{id}/history. Live history is currently available only
// while the session is running: other states return a 409 TaskNotRunning
// *APIError, an unknown or erased session returns 404 TaskNotFound, and a
// session started with data_policy.retention "none" returns 403
// HistoryDisabled (see APIError.IsHistoryDisabled). Replace any previous view
// with each result rather than appending.
func (c *SessionsClient) History(ctx context.Context, id string) (*Response[SessionHistory], error) {
	p, err := c.t.path("sessions", id)
	if err != nil {
		return nil, err
	}
	var out SessionHistory
	r, err := c.t.call(ctx, http.MethodGet, p+"/history", nil, nil, &out, nil, 0)
	if err != nil {
		return nil, err
	}
	out.Status = strings.ToLower(out.Status)
	if out.Items == nil {
		out.Items = []HistoryMessage{}
	}
	return response(r, out), nil
}

func validateSessionTransport(t SessionTransport) error {
	if t.Type == "telephony" {
		if strings.TrimSpace(t.From) == "" || len(t.From) > 64 {
			return invalid("v3: telephony transport requires a from number ID of at most 64 characters")
		}
		if !validE164(t.To) {
			return invalid("v3: telephony transport to must be an E.164 phone number")
		}
		if t.Channel != "" || t.UID != "" || len(t.SubscribeUIDs) > 0 || t.Token != "" || t.Encryption != nil || t.AudioScenario != "" || t.Geofence != nil {
			return invalid("v3: telephony transport cannot include RTC fields")
		}
		if err := validateCallPolicy(t.CallPolicy); err != nil {
			return err
		}
		return nil
	}
	if t.Type != "rtc" {
		return invalid("v3: session transport type must be rtc or telephony")
	}
	if strings.TrimSpace(t.Channel) == "" {
		return invalid("v3: session transport channel is required")
	}
	if len(t.Channel) > 64 {
		return invalid("v3: session transport channel must not exceed 64 UTF-8 bytes")
	}
	if t.UID != "" && !validRTCUID(t.UID, true) {
		return invalid("v3: session transport uid must be a numeric UID string or a non-empty string UID")
	}
	if len(t.SubscribeUIDs) != 1 || !validRTCUID(t.SubscribeUIDs[0], false) {
		return invalid("v3: session transport requires exactly one valid subscribe UID")
	}
	if t.UID != "" && t.UID != "0" && isNumericUID(t.UID) != isNumericUID(t.SubscribeUIDs[0]) {
		return invalid("v3: agent and subscriber UIDs must use the same UID type")
	}
	if t.AudioScenario != "" && t.AudioScenario != "aiserver" && t.AudioScenario != "chorus" {
		return invalid("v3: audio_scenario must be aiserver or chorus")
	}
	if t.Encryption != nil {
		modes := map[string]bool{"aes_128_xts": true, "aes_128_ecb": true, "aes_256_xts": true, "sm4_128_ecb": true, "aes_128_gcm": true, "aes_256_gcm": true, "aes_128_gcm2": true, "aes_256_gcm2": true}
		if t.Encryption.Salt != "" || strings.HasSuffix(t.Encryption.Mode, "_gcm2") {
			salt, err := base64.StdEncoding.DecodeString(t.Encryption.Salt)
			if err != nil || len(salt) != 32 || len(t.Encryption.Salt) != 44 {
				return invalid("v3: RTC salt must encode 32 bytes")
			}
		}
		if !modes[t.Encryption.Mode] || strings.TrimSpace(t.Encryption.Key) == "" {
			return invalid("v3: RTC encryption requires a supported mode and non-empty key")
		}
	}
	if t.Geofence != nil {
		areas := map[string]bool{"global": true, "north_america": true, "europe": true, "asia": true, "india": true, "japan": true}
		if !areas[t.Geofence.Area] || (t.Geofence.ExcludeArea != "" && (t.Geofence.Area != "global" || !areas[t.Geofence.ExcludeArea] || t.Geofence.ExcludeArea == "global")) {
			return invalid("v3: invalid RTC geofence")
		}
	}
	return nil
}

func validRTCUID(value string, allowZero bool) bool {
	if utf8.RuneCountInString(value) > 255 || strings.TrimSpace(value) == "" || value == "*" {
		return false
	}
	if isNumericUID(value) {
		n, err := strconv.ParseUint(value, 10, 64)
		if err != nil || n > 2147483647 {
			return false
		}
		if !allowZero && value == "0" {
			return false
		}
		if len(value) > 1 && value[0] == '0' {
			return false
		}
		return true
	}
	return true
}

func validateTransferRules(enabled *bool, rules []TransferRule) error {
	if len(rules) > 32 {
		return invalid("v3: call policy transfer cannot exceed 32 rules")
	}
	if enabled != nil && *enabled && len(rules) == 0 {
		return invalid("v3: transfer_enabled requires at least one transfer rule")
	}
	for i, rule := range rules {
		if strings.TrimSpace(rule.To) == "" || len(rule.To) > 2048 {
			return invalidf("v3: transfer[%d].to must be 1-2048 characters", i)
		}
		if strings.TrimSpace(rule.Condition) == "" || len(rule.Condition) > 4096 {
			return invalidf("v3: transfer[%d].condition must be non-blank and at most 4096 characters", i)
		}
		if rule.Mode != "" && rule.Mode != "refer" && rule.Mode != "invite" {
			return invalidf("v3: transfer[%d].mode must be refer or invite", i)
		}
		if rule.MaxRingDurationMS != nil && (*rule.MaxRingDurationMS < 3000 || *rule.MaxRingDurationMS > 120000) {
			return invalidf("v3: transfer[%d].max_ring_duration_ms must be between 3000 and 120000", i)
		}
		if len(rule.Headers) > 32 {
			return invalidf("v3: transfer[%d].headers cannot exceed 32 entries", i)
		}
		for name, val := range rule.Headers {
			lower := strings.ToLower(name)
			if !strings.HasPrefix(lower, "x-") && lower != "user-to-user" {
				return invalidf("v3: transfer[%d].headers[%q] must start with X- or be User-to-User", i, name)
			}
			if len(val) > 4096 || strings.Contains(val, "$secrets.") {
				return invalidf("v3: invalid transfer[%d].headers[%q] value", i, name)
			}
		}
	}
	return nil
}

func validateCallPolicy(policy *CampaignCallPolicy) error {
	if policy == nil {
		return nil
	}
	if policy.MaxRingDurationMS != nil && (*policy.MaxRingDurationMS < 3000 || *policy.MaxRingDurationMS > 120000) {
		return invalid("v3: call_policy.max_ring_duration_ms must be between 3000 and 120000")
	}
	if policy.MaxCallDurationMS != nil && (*policy.MaxCallDurationMS < 1000 || *policy.MaxCallDurationMS > 259200000) {
		return invalid("v3: call_policy.max_call_duration_ms must be between 1000 and 259200000")
	}
	if policy.MaxSilenceDurationMS != nil && (*policy.MaxSilenceDurationMS < 5000 || *policy.MaxSilenceDurationMS > 259200000) {
		return invalid("v3: call_policy.max_silence_duration_ms must be between 5000 and 259200000")
	}
	return validateTransferRules(policy.TransferEnabled, policy.Transfer)
}

func validE164(value string) bool {
	if len(value) < 3 || len(value) > 16 || value[0] != '+' || value[1] < '1' || value[1] > '9' {
		return false
	}
	for _, r := range value[2:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func isNumericUID(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func validateSessionLifecycle(lifecycle *SessionLifecycle) error {
	if lifecycle == nil {
		return nil
	}
	if lifecycle.IdleTimeoutMS != nil && (*lifecycle.IdleTimeoutMS < 0 || *lifecycle.IdleTimeoutMS > 259200000) {
		return invalid("v3: idle_timeout_ms must be between 0 and 259200000")
	}
	if lifecycle.MaxDurationMS != nil && (*lifecycle.MaxDurationMS < 1000 || *lifecycle.MaxDurationMS > 259200000) {
		return invalid("v3: max_duration_ms must be between 1000 and 259200000")
	}
	maximum := 300000
	if lifecycle.MaxDurationMS != nil {
		maximum = *lifecycle.MaxDurationMS
	}
	if lifecycle.IdleTimeoutMS != nil && *lifecycle.IdleTimeoutMS > maximum {
		return invalid("v3: idle_timeout_ms must not exceed max_duration_ms")
	}
	if lifecycle.GracefulStop != nil && lifecycle.GracefulStop.TimeoutMS != nil && (*lifecycle.GracefulStop.TimeoutMS < 0 || *lifecycle.GracefulStop.TimeoutMS > 120000) {
		return invalid("v3: graceful_stop.timeout_ms must be between 0 and 120000")
	}
	return nil
}

func validateDataPolicy(policy *DataPolicy) error {
	if policy != nil && policy.Retention != "" && policy.Retention != "30_days" && policy.Retention != "none" {
		return invalid("v3: data_policy.retention must be 30_days or none")
	}
	return nil
}

var sessionValueNameRE = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func validateSessionValues(values map[string]any) error {
	for name, value := range values {
		if !sessionValueNameRE.MatchString(name) {
			return invalidf("v3: invalid session value name %q", name)
		}
		switch value.(type) {
		case string, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, json.Number:
		default:
			return invalidf("v3: session value %q must be a string, number, or boolean", name)
		}
	}
	return nil
}

// validatePreviewPipeline also checks map-based merge patches before transport.
func validatePreviewPipeline(value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return &ValidationError{Message: "v3: pipeline cannot be encoded as JSON", Err: err}
	}
	var pipeline map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &pipeline); err != nil {
		return &ValidationError{Message: "v3: pipeline must be a JSON object", Err: err}
	}
	if raw, ok := pipeline["mode"]; ok && string(raw) != "null" {
		var mode string
		if err := json.Unmarshal(raw, &mode); err != nil {
			return &ValidationError{Message: "v3: pipeline mode must be a string", Err: err}
		}
		if mode != "cascaded" && mode != "realtime" {
			return invalid("v3: pipeline mode must be cascaded or realtime")
		}
	}
	return nil
}

func validateCreatePipeline(p *Pipeline, saved bool) error {
	if p == nil {
		return nil
	}
	if p.Mode == "" {
		return invalid("v3: pipeline cannot be empty; omit pipeline for managed defaults or set mode to cascaded or realtime")
	}
	if err := validatePreviewPipeline(p); err != nil {
		return err
	}
	if p.Mode == "cascaded" {
		if p.MLLM != nil {
			return invalid("v3: cascaded pipeline cannot include mllm")
		}
		for _, stage := range []struct {
			name   string
			config map[string]any
		}{{"llm", p.LLM}, {"tts", p.TTS}} {
			if len(stage.config) == 0 {
				return invalidf("v3: cascaded pipeline is missing the required %s stage", stage.name)
			}
		}
		if p.TurnDetection != nil {
			if tdType, ok := p.TurnDetection["type"].(string); ok && tdType != "" {
				return invalid("v3: cascaded pipeline cannot use realtime turn detection")
			}
		}
		return nil
	}
	if p.Mode != "realtime" {
		return invalid("v3: pipeline mode must be cascaded or realtime")
	}
	if p.MLLM == nil || p.ASR != nil || p.LLM != nil || p.TTS != nil {
		return invalid("v3: invalid realtime pipeline")
	}
	if _, nested := p.MLLM["turn_detection"]; nested {
		return invalid("v3: set realtime turn detection on pipeline.turn_detection, not pipeline.mllm.turn_detection")
	}
	if err := validateMLLMStage(p.MLLM, saved); err != nil {
		return err
	}
	if p.TurnDetection != nil {
		if err := validateRealtimeTurnDetection(p.TurnDetection); err != nil {
			return err
		}
	}
	return nil
}

func isKnownGAMLLMVendor(vendor string) bool {
	switch vendor {
	case "openai", "azure", "gemini", "vertexai", "openai_gpt_live", "xai":
		return true
	default:
		return false
	}
}

func validateMLLMStage(mllm map[string]any, saved bool) error {
	vendor, ok := mllm["vendor"].(string)
	if !ok || strings.TrimSpace(vendor) == "" {
		return invalid("v3: invalid MLLM vendor")
	}
	var cred struct {
		Mode   string
		Fields map[string]string
	}
	b, err := json.Marshal(mllm["credential"])
	if err != nil || json.Unmarshal(b, &cred) != nil || cred.Mode != "byok" || len(cred.Fields) == 0 {
		return invalid("v3: invalid MLLM credential")
	}
	if isKnownGAMLLMVendor(vendor) {
		if len(cred.Fields) != 1 || (cred.Fields["api_key"] == "" && (vendor != "vertexai" || cred.Fields["adc_credentials_string"] == "")) {
			return invalid("v3: invalid MLLM credential")
		}
	} else {
		for _, v := range cred.Fields {
			if v == "" {
				return invalid("v3: invalid MLLM credential")
			}
		}
	}
	if saved {
		for _, v := range cred.Fields {
			if !isRealtimeReference(v) {
				return invalid("v3: saved MLLM credentials require secret references")
			}
		}
	}
	endpoint, _ := mllm["url"].(string)
	if endpoint == "" && vendor == "azure" {
		return invalid("v3: Azure requires a realtime endpoint")
	}
	if endpoint != "" {
		u, err := url.Parse(endpoint)
		if vendor == "gemini" || vendor == "vertexai" || err != nil || u.Scheme != "wss" || u.Hostname() == "" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
			return invalid("v3: invalid realtime endpoint")
		}
	}
	if err := validateMLLMExtraFields(mllm); err != nil {
		return err
	}
	return nil
}

func validateMLLMExtraFields(mllm map[string]any) error {
	if rawMaxHistory, ok := mllm["max_history"]; ok && rawMaxHistory != nil {
		n, ok := jsonNumberToInt(rawMaxHistory)
		if !ok || n < 1 || n > 1024 {
			return invalid("v3: mllm.max_history must be an integer between 1 and 1024")
		}
	}
	if rawHeaders, ok := mllm["headers"]; ok && rawHeaders != nil {
		encoded, err := json.Marshal(rawHeaders)
		var headers map[string]*string
		if err != nil || json.Unmarshal(encoded, &headers) != nil {
			return invalid("v3: mllm.headers must be a map of strings")
		}
		for name, val := range headers {
			if val != nil && strings.Contains(*val, "$secrets.") {
				return invalidf("v3: mllm.headers[%q] cannot contain secret references", name)
			}
		}
	}
	if params, ok := mllm["params"].(map[string]any); ok {
		if rawHTTP, exists := params["http_options"]; exists && rawHTTP != nil {
			encoded, err := json.Marshal(rawHTTP)
			var opts map[string]any
			if err != nil || json.Unmarshal(encoded, &opts) != nil {
				return invalid("v3: mllm.params.http_options must be an object")
			}
			if len(opts) != 1 || opts["api_version"] != "v1beta" {
				return invalid(`v3: mllm.params.http_options only supports {"api_version":"v1beta"}`)
			}
		}
	}
	return nil
}

func validateRealtimeTurnDetection(td map[string]any) error {
	encoded, err := json.Marshal(td)
	if err != nil {
		return &ValidationError{Message: "v3: invalid realtime turn_detection", Err: err}
	}
	var m map[string]any
	if err := json.Unmarshal(encoded, &m); err != nil {
		return invalid("v3: realtime turn_detection must be a JSON object")
	}
	if len(m) == 0 {
		return nil
	}
	tdType, _ := m["type"].(string)
	switch tdType {
	case "server_vad":
		if raw, ok := m["threshold"]; ok && raw != nil {
			v, ok := raw.(float64)
			if !ok || v < 0 || v > 1 {
				return invalid("v3: server_vad.threshold must be between 0 and 1")
			}
		}
		for _, key := range []string{"prefix_padding_ms", "silence_duration_ms", "idle_timeout_ms"} {
			if raw, ok := m[key]; ok && raw != nil {
				v, ok := jsonNumberToInt(raw)
				if !ok || v < 0 {
					return invalidf("v3: server_vad.%s must be a non-negative integer", key)
				}
			}
		}
		for _, key := range []string{"start_of_speech_sensitivity", "end_of_speech_sensitivity"} {
			if raw, ok := m[key]; ok && raw != nil {
				v, ok := raw.(string)
				if !ok || (v != RealtimeSensitivityHigh && v != RealtimeSensitivityLow) {
					return invalidf("v3: server_vad.%s must be \"high\" or \"low\"", key)
				}
			}
		}
	case "semantic_vad":
		if raw, ok := m["eagerness"]; ok && raw != nil {
			v, ok := raw.(string)
			switch v {
			case "auto", "low", "medium", "high":
			default:
				if !ok || v != "" {
					return invalidf("v3: semantic_vad.eagerness must be auto, low, medium, or high")
				}
			}
		}
	case "agora_vad":
		if raw, ok := m["threshold"]; ok && raw != nil {
			v, ok := raw.(float64)
			if !ok || v <= 0 || v >= 1 {
				return invalid("v3: agora_vad.threshold must be strictly between 0 and 1")
			}
		}
		for _, key := range []string{"interrupt_duration_ms", "speaking_interrupt_duration_ms", "prefix_padding_ms", "silence_duration_ms"} {
			if raw, ok := m[key]; ok && raw != nil {
				v, ok := jsonNumberToInt(raw)
				if !ok || v < 0 {
					return invalidf("v3: agora_vad.%s must be a non-negative integer", key)
				}
			}
		}
	default:
		return invalidf("v3: realtime turn_detection.type must be server_vad, semantic_vad, or agora_vad")
	}
	return nil
}

func jsonNumberToInt(raw any) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		if float64(int(v)) != v {
			return 0, false
		}
		return int(v), true
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return int(n), true
	default:
		return 0, false
	}
}

func isRealtimeReference(value string) bool {
	parts := strings.Split(value, ".")
	return len(parts) == 3 && parts[0] == "$secrets" && validateSecretName(parts[1]) == nil && validateSecretName(parts[2]) == nil
}

func validateSavedPipelinePatchMap(patch AgentPatch) error {
	if patch == nil {
		return nil
	}
	value, exists := patch["pipeline"]
	if !exists {
		return nil
	}
	if value == nil {
		return invalid("v3: pipeline cannot be null; omit pipeline to keep it unchanged")
	}
	return validateSavedPipelinePatch(value)
}

func validateSavedPipelinePatch(value any) error {
	if err := validatePreviewPipeline(value); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return invalid("v3: invalid pipeline patch")
	}
	var rawMap map[string]any
	if err := json.Unmarshal(data, &rawMap); err != nil {
		return invalid("v3: pipeline must be a JSON object")
	}
	if mllm, ok := rawMap["mllm"].(map[string]any); ok {
		if _, nested := mllm["turn_detection"]; nested {
			return invalid("v3: set realtime turn detection on pipeline.turn_detection, not pipeline.mllm.turn_detection")
		}
		if err := validateMLLMExtraFields(mllm); err != nil {
			return err
		}
	}
	if td, ok := rawMap["turn_detection"].(map[string]any); ok {
		if tdType, hasType := td["type"].(string); hasType && tdType != "" {
			if err := validateRealtimeTurnDetection(td); err != nil {
				return err
			}
		}
	}
	var patch struct {
		MLLM struct {
			Credential struct{ Fields map[string]*string }
		}
	}
	if err := json.Unmarshal(data, &patch); err != nil {
		return invalid("v3: invalid realtime patch")
	}
	for _, v := range patch.MLLM.Credential.Fields {
		if v != nil && !isRealtimeReference(*v) {
			return invalid("v3: saved MLLM credentials require secret references")
		}
	}
	return nil
}
