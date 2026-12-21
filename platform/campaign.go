package platform

import (
	"context"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// CampaignCreate contains the supported inline campaign creation contract.
// Contacts are immutable after creation. Source numbers must belong to the project.
type CampaignCreate struct {
	Name       string             `json:"name"`
	AgentID    string             `json:"agent_id"`
	Transport  CampaignTransport  `json:"transport"`
	Contacts   []CampaignContact  `json:"contacts"`
	Schedule   CampaignSchedule   `json:"schedule"`
	Lifecycle  *CampaignLifecycle `json:"lifecycle,omitempty"`
	Pacing     *CampaignPacing    `json:"pacing,omitempty"`
	DataPolicy *DataPolicy        `json:"data_policy,omitempty"`
}
type CampaignContact struct {
	Phone  string         `json:"phone"`
	Values map[string]any `json:"values,omitempty"`
}

// From uses the canonical array form accepted by the API, including one number.
type CampaignTransport struct {
	Type       string              `json:"type"`
	From       []string            `json:"from"`
	CallPolicy *CampaignCallPolicy `json:"call_policy,omitempty"`
}
type CampaignCallPolicy struct {
	MaxRingDurationMS    *int                   `json:"max_ring_duration_ms,omitempty"`
	MaxCallDurationMS    *int                   `json:"max_call_duration_ms,omitempty"`
	MaxSilenceDurationMS *int                   `json:"max_silence_duration_ms,omitempty"`
	EndCall              *CampaignEndCallPolicy `json:"end_call,omitempty"`
	TransferEnabled      *bool                  `json:"transfer_enabled,omitempty"`
	Transfer             []TransferRule         `json:"transfer,omitempty"`
}

// CallPolicy aliases CampaignCallPolicy for outbound telephony sessions.
type CallPolicy = CampaignCallPolicy
type CampaignEndCallPolicy struct {
	OnUserRequest bool `json:"on_user_request,omitempty"`
	OnAIAssistant bool `json:"on_ai_assistant,omitempty"`
	OnVoicemail   bool `json:"on_voicemail,omitempty"`
}
type CampaignLifecycle = SessionLifecycle

type CampaignPacing struct {
	MaxConcurrent     *int `json:"max_concurrent,omitempty"`
	MaxCallsPerSecond *int `json:"max_calls_per_second,omitempty"`
}

// Mode is immediate or scheduled. Scheduled requires timezone, start and end.
// Times are local to the IANA timezone; start/end use YYYY-MM-DDTHH:MM.
type CampaignSchedule struct {
	Mode     string               `json:"mode"`
	Timezone string               `json:"timezone,omitempty"`
	Start    string               `json:"start,omitempty"`
	End      string               `json:"end,omitempty"`
	Days     []CampaignCallingDay `json:"days,omitempty"`
}
type CampaignCallingDay struct {
	Weekday string              `json:"weekday"`
	Ranges  []CampaignTimeRange `json:"ranges"`
}
type CampaignTimeRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// CampaignPatch preserves omission, explicit null and empty objects.
// Allowed keys are lifecycle, pacing, schedule and transport (call_policy only).
// Pacing merges; schedule and call policy replace. After dialing starts only
// pacing is editable. Server validation errors are preserved unchanged.
type CampaignPatch map[string]any
type Campaign struct {
	CampaignID string            `json:"campaign_id"`
	Name       string            `json:"name"`
	Status     string            `json:"status"`
	AgentID    string            `json:"agent_id"`
	Transport  CampaignTransport `json:"transport"`
	Lifecycle  CampaignLifecycle `json:"lifecycle"`
	Schedule   CampaignSchedule  `json:"schedule"`
	Counts     CampaignCounts    `json:"counts"`
	CreateTS   int64             `json:"create_ts"`
	StartTS    *int64            `json:"start_ts"`
	CompleteTS *int64            `json:"complete_ts"`
	Failure    *CampaignFailure  `json:"failure"`
}
type CampaignCounts struct {
	Contacts  int `json:"contacts"`
	Pending   int `json:"pending"`
	Calling   int `json:"calling"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Canceled  int `json:"canceled"`
}
type CampaignFailure = Failure
type CampaignDeleteResponse struct {
	Deleted bool `json:"deleted"`
}
type CampaignListOptions struct {
	ListOptions
	Status string
}
type CampaignWriteOptions struct{ IdempotencyKey string }
type CampaignsClient struct{ t *transport }

func campaignWriteHeaders(opts []CampaignWriteOptions) (http.Header, error) {
	if len(opts) > 1 {
		return nil, invalid("v3: at most one campaign write options value is accepted")
	}
	headers := http.Header{}
	if len(opts) == 1 && opts[0].IdempotencyKey != "" {
		key := opts[0].IdempotencyKey
		if err := validateIdempotencyKey(key); err != nil {
			return nil, err
		}
		headers.Set("Idempotency-Key", key)
	}
	return headers, nil
}

var (
	campaignDestinationRE = regexp.MustCompile(`^(?:\+[0-9]+|[A-Za-z0-9][A-Za-z0-9_.-]*)$`)
	wallClockStartRE      = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	wallClockEndRE        = regexp.MustCompile(`^(([01][0-9]|2[0-3]):[0-5][0-9]|24:00)$`)
	localDateTimeRE       = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])T([01][0-9]|2[0-3]):[0-5][0-9]$`)
)

func validateCampaignDestination(phone string) error {
	if len(phone) < 1 || len(phone) > 30 || !campaignDestinationRE.MatchString(phone) {
		return invalidf("v3: invalid campaign contact destination %q", phone)
	}
	return nil
}

func validateCampaignSchedule(schedule CampaignSchedule) error {
	if schedule.Mode == "" {
		return nil
	}
	switch schedule.Mode {
	case "immediate":
		if len(schedule.Days) > 0 && strings.TrimSpace(schedule.Timezone) == "" {
			return invalid("v3: campaign schedule timezone is required when days are specified")
		}
		if schedule.Start != "" || schedule.End != "" {
			return invalid("v3: immediate campaign schedule cannot specify start or end")
		}
	case "scheduled":
		if strings.TrimSpace(schedule.Timezone) == "" {
			return invalid("v3: scheduled campaign requires timezone")
		}
		if !localDateTimeRE.MatchString(schedule.Start) || !localDateTimeRE.MatchString(schedule.End) {
			return invalid("v3: scheduled campaign start and end must use YYYY-MM-DDTHH:MM format")
		}
		if schedule.End <= schedule.Start {
			return invalid("v3: scheduled campaign end must be later than start")
		}
	default:
		return invalidf("v3: invalid campaign schedule mode %q", schedule.Mode)
	}
	if len(schedule.Days) > 7 {
		return invalid("v3: campaign schedule days cannot exceed 7 entries")
	}
	weekdays := map[string]bool{"mon": true, "tue": true, "wed": true, "thu": true, "fri": true, "sat": true, "sun": true}
	seenDays := map[string]bool{}
	for _, day := range schedule.Days {
		if !weekdays[day.Weekday] {
			return invalidf("v3: invalid campaign schedule weekday %q", day.Weekday)
		}
		if seenDays[day.Weekday] {
			return invalidf("v3: duplicate campaign schedule weekday %q", day.Weekday)
		}
		seenDays[day.Weekday] = true
		if len(day.Ranges) < 1 || len(day.Ranges) > 10 {
			return invalidf("v3: campaign schedule day %q must have 1-10 time ranges", day.Weekday)
		}
		ranges := append([]CampaignTimeRange(nil), day.Ranges...)
		for _, r := range ranges {
			if !wallClockStartRE.MatchString(r.Start) || !wallClockEndRE.MatchString(r.End) {
				return invalidf("v3: invalid campaign schedule window %q-%q", r.Start, r.End)
			}
			if r.End <= r.Start {
				return invalidf("v3: campaign schedule window end %q must be later than start %q", r.End, r.Start)
			}
		}
		sort.Slice(ranges, func(i, j int) bool { return ranges[i].Start < ranges[j].Start })
		for i := 1; i < len(ranges); i++ {
			if ranges[i].Start < ranges[i-1].End {
				return invalidf("v3: overlapping campaign schedule windows on %q", day.Weekday)
			}
		}
	}
	return nil
}

func (c *CampaignsClient) Create(ctx context.Context, body CampaignCreate, opts ...CampaignWriteOptions) (*Response[Campaign], error) {
	if err := validateSessionLifecycle(body.Lifecycle); err != nil {
		return nil, err
	}
	if err := validateCallPolicy(body.Transport.CallPolicy); err != nil {
		return nil, err
	}
	if err := validateDataPolicy(body.DataPolicy); err != nil {
		return nil, err
	}
	if err := validateCampaignSchedule(body.Schedule); err != nil {
		return nil, err
	}
	for _, contact := range body.Contacts {
		if err := validateCampaignDestination(contact.Phone); err != nil {
			return nil, err
		}
		if err := validateSessionValues(contact.Values); err != nil {
			return nil, err
		}
	}
	headers, err := campaignWriteHeaders(opts)
	if err != nil {
		return nil, err
	}
	p, err := c.t.path("campaigns")
	if err != nil {
		return nil, err
	}
	var out Campaign
	raw, err := c.t.call(ctx, http.MethodPost, p, nil, body, &out, headers, 1)
	if err != nil {
		return nil, err
	}
	return response(raw, out), nil
}
func (c *CampaignsClient) List(ctx context.Context, opts CampaignListOptions) (*Response[Page[Campaign]], error) {
	p, err := c.t.path("campaigns")
	if err != nil {
		return nil, err
	}
	query := listQuery(opts.ListOptions)
	if opts.Status != "" {
		query.Set("status", opts.Status)
	}
	var out Page[Campaign]
	raw, err := c.t.call(ctx, http.MethodGet, p, query, nil, &out, nil, 0)
	if err != nil {
		return nil, err
	}
	return response(raw, out), nil
}
func (c *CampaignsClient) Get(ctx context.Context, id string) (*Response[Campaign], error) {
	p, err := c.t.path("campaigns", id)
	if err != nil {
		return nil, err
	}
	var out Campaign
	raw, err := c.t.call(ctx, http.MethodGet, p, nil, nil, &out, nil, 0)
	if err != nil {
		return nil, err
	}
	return response(raw, out), nil
}
func (c *CampaignsClient) Update(ctx context.Context, id, ifMatch string, body CampaignPatch) (*Response[Campaign], error) {
	if err := requiredETag(ifMatch); err != nil {
		return nil, err
	}
	p, err := c.t.path("campaigns", id)
	if err != nil {
		return nil, err
	}
	var out Campaign
	raw, err := c.t.call(ctx, http.MethodPatch, p, nil, body, &out, etagHeader(ifMatch), 1)
	if err != nil {
		return nil, precondition(ctx, err, func(ctx context.Context) (any, string, error) {
			r, e := (&CampaignsClient{t: c.t.forLatestRead()}).Get(ctx, id)
			if e != nil {
				return nil, "", e
			}
			return latest(r)
		})
	}
	return response(raw, out), nil
}
func (c *CampaignsClient) Delete(ctx context.Context, id string) (*Response[CampaignDeleteResponse], error) {
	p, err := c.t.path("campaigns", id)
	if err != nil {
		return nil, err
	}
	var out CampaignDeleteResponse
	raw, err := c.t.call(ctx, http.MethodDelete, p, nil, nil, &out, nil, 1)
	if err != nil {
		return nil, err
	}
	return response(raw, out), nil
}
func (c *CampaignsClient) action(ctx context.Context, id, action string, opts []CampaignWriteOptions) (*Response[Campaign], error) {
	headers, err := campaignWriteHeaders(opts)
	if err != nil {
		return nil, err
	}
	p, err := c.t.path("campaigns", id)
	if err != nil {
		return nil, err
	}
	var out Campaign
	raw, err := c.t.call(ctx, http.MethodPost, p+":"+action, nil, nil, &out, headers, 1)
	if err != nil {
		return nil, err
	}
	return response(raw, out), nil
}
func (c *CampaignsClient) Pause(ctx context.Context, id string, opts ...CampaignWriteOptions) (*Response[Campaign], error) {
	return c.action(ctx, id, "pause", opts)
}
func (c *CampaignsClient) Resume(ctx context.Context, id string, opts ...CampaignWriteOptions) (*Response[Campaign], error) {
	return c.action(ctx, id, "resume", opts)
}
func (c *CampaignsClient) Cancel(ctx context.Context, id string, opts ...CampaignWriteOptions) (*Response[Campaign], error) {
	return c.action(ctx, id, "cancel", opts)
}
