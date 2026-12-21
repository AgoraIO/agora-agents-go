package agentkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

type AssignNumberOptions struct {
	CallPolicy        *InboundCallPolicy
	MaxCallDurationMS *int
	// Deprecated: Use MaxCallDurationMS. Explicitly converted to max_call_duration_ms (*1000).
	MaxCallDurationSeconds *int
	MaxSilenceDurationMs   *int
	TransferEnabled        *bool
	Transfer               []platform.TransferRule
}

// ListNumbers scans this project's number pages for inbound assignments to d.ID.
// The v3 list endpoint has no agent filter, so the scan cost grows with the
// project's total number count. It does not make per-number GET requests.
func (d *SavedAgent) ListNumbers(ctx context.Context) ([]platform.Number, error) {
	if d == nil || d.client == nil || d.ID == "" {
		return nil, invalidV3("agentkit: saved agent with ID and client is required")
	}
	out := []platform.Number{}
	cursor := ""
	seen := map[string]bool{}
	for {
		page, err := d.client.Numbers.List(ctx, platform.ListOptions{Limit: 100, Cursor: cursor})
		if err != nil {
			return nil, err
		}
		for _, number := range page.Body.Data.List {
			assigned, err := inboundAgentID(number.Inbound)
			if err != nil {
				return nil, platform.ContractViolation(page, fmt.Errorf("invalid inbound value for number %s: %w", number.NumberID, err))
			}
			if assigned == d.ID {
				out = append(out, number)
			}
		}
		if !page.Body.HasMore {
			return out, nil
		}
		if err := nextCursorProblem(page, seen); err != nil {
			return nil, err
		}
		cursor = *page.Body.NextCursor
		seen[cursor] = true
	}
}

// AssignNumber resolves either a number ID or its E.164 value in this project,
// then binds its inbound agent_id with If-Match. A number must already exist.
func (d *SavedAgent) AssignNumber(ctx context.Context, number any, opts AssignNumberOptions) (*platform.Number, error) {
	if opts.MaxCallDurationMS != nil && opts.MaxCallDurationSeconds != nil {
		return nil, invalidV3("agentkit: specify either MaxCallDurationMS or MaxCallDurationSeconds, not both")
	}
	policy := map[string]any{}
	if opts.CallPolicy != nil {
		encoded, err := json.Marshal(opts.CallPolicy)
		if err != nil {
			return nil, err
		}
		if err = json.Unmarshal(encoded, &policy); err != nil {
			return nil, err
		}
		if opts.CallPolicy.MaxCallDurationMS != nil && (*opts.CallPolicy.MaxCallDurationMS < 1000 || *opts.CallPolicy.MaxCallDurationMS > 259200000) {
			return nil, invalidV3("agentkit: max call duration must be between 1000 and 259200000 ms")
		}
		if opts.CallPolicy.MaxSilenceDurationMS != nil && (*opts.CallPolicy.MaxSilenceDurationMS < 5000 || *opts.CallPolicy.MaxSilenceDurationMS > 259200000) {
			return nil, invalidV3("agentkit: max silence duration must be between 5000 and 259200000 ms")
		}
	}
	if opts.MaxCallDurationMS != nil {
		if *opts.MaxCallDurationMS < 1000 || *opts.MaxCallDurationMS > 259200000 {
			return nil, invalidV3("agentkit: max call duration must be between 1000 and 259200000 ms")
		}
		policy["max_call_duration_ms"] = *opts.MaxCallDurationMS
	}
	if opts.MaxCallDurationSeconds != nil {
		if *opts.MaxCallDurationSeconds < 1 || *opts.MaxCallDurationSeconds > 259200 {
			return nil, invalidV3("agentkit: max call duration must be between 1 and 259200 seconds")
		}
		policy["max_call_duration_ms"] = *opts.MaxCallDurationSeconds * 1000
	}
	if opts.MaxSilenceDurationMs != nil {
		if *opts.MaxSilenceDurationMs < 5000 || *opts.MaxSilenceDurationMs > 259200000 {
			return nil, invalidV3("agentkit: max silence duration must be between 5000 and 259200000 ms")
		}
		policy["max_silence_duration_ms"] = *opts.MaxSilenceDurationMs
	}
	if opts.TransferEnabled != nil {
		policy["transfer_enabled"] = *opts.TransferEnabled
	}
	if opts.Transfer != nil {
		policy["transfer"] = opts.Transfer
	}
	if enabled, _ := policy["transfer_enabled"].(bool); enabled {
		var ruleCount int
		switch rules := policy["transfer"].(type) {
		case []platform.TransferRule:
			ruleCount = len(rules)
		case []any:
			ruleCount = len(rules)
		}
		if ruleCount == 0 {
			return nil, invalidV3("agentkit: transfer_enabled requires at least one transfer rule")
		}
	}
	return d.setNumber(ctx, number, d.ID, policy)
}

func inboundAgentID(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	var inbound struct {
		AgentID *string `json:"agent_id"`
		Agent   *string `json:"agent"`
	}
	if err := json.Unmarshal(raw, &inbound); err != nil {
		return "", err
	}
	assigned := inbound.AgentID
	if assigned == nil {
		assigned = inbound.Agent
	}
	if assigned == nil {
		return "", nil
	}
	return *assigned, nil
}

func (d *SavedAgent) UnassignNumber(ctx context.Context, number any) (*platform.Number, error) {
	return d.setNumber(ctx, number, nil, nil)
}

func (d *SavedAgent) setNumber(ctx context.Context, number any, agent any, policy map[string]any) (*platform.Number, error) {
	current, err := d.resolveNumber(ctx, number)
	if err != nil {
		return nil, err
	}
	for attempt := 0; attempt < 2; attempt++ {
		if agent == nil {
			assigned, parseErr := inboundAgentID(current.Body.Inbound)
			if parseErr != nil {
				return nil, platform.ContractViolation(current, fmt.Errorf("invalid inbound value for number %s: %w", current.Body.NumberID, parseErr))
			}
			if assigned != "" && assigned != d.ID {
				return nil, errors.Join(ErrPreconditionFailed, &platform.PreconditionFailedError{
					Cause: &platform.APIError{
						StatusCode: http.StatusPreconditionFailed,
						Reason:     "PreconditionFailed",
						Detail:     fmt.Sprintf("number %s is assigned to agent %s, not %s", current.Body.NumberID, assigned, d.ID),
					},
				})
			}
		}
		inbound := map[string]any{"agent_id": agent}
		if policy != nil {
			inbound["call_policy"] = policy
		}
		if strings.TrimSpace(current.ETag) == "" {
			return nil, platform.ContractViolation(current, errors.New("number response has no ETag"))
		}
		r, err := d.client.Numbers.Update(ctx, current.Body.NumberID, current.ETag, platform.NumberPatch{"inbound": inbound})
		if err == nil {
			return &r.Body, nil
		}
		var conflict *platform.PreconditionFailedError
		if !errors.As(err, &conflict) || attempt == 1 {
			return nil, translatePrecondition(err)
		}
		current, err = d.client.Numbers.Get(ctx, current.Body.NumberID)
		if err != nil {
			return nil, err
		}
	}
	return nil, errors.New("agentkit: number update failed")
}

func (d *SavedAgent) resolveNumber(ctx context.Context, number any) (*platform.Response[platform.Number], error) {
	var input string
	switch n := number.(type) {
	case string:
		input = n
	case platform.Number:
		input = n.NumberID
	case *platform.Number:
		if n != nil {
			input = n.NumberID
		}
	default:
		return nil, fmt.Errorf("%w: invalid number type", ErrNumberNotFound)
	}
	if strings.TrimSpace(input) == "" {
		return nil, fmt.Errorf("%w: empty number", ErrNumberNotFound)
	}
	// The API's canonical identifier is number_id. E.164 values require a scan:
	// GET /numbers has no number filter in the staging schema.
	if !strings.HasPrefix(input, "+") {
		got, err := d.client.Numbers.Get(ctx, input)
		if err == nil {
			return got, nil
		}
		return nil, err
	}
	cursor := ""
	seen := map[string]bool{}
	for {
		page, err := d.client.Numbers.List(ctx, platform.ListOptions{Limit: 100, Cursor: cursor})
		if err != nil {
			return nil, err
		}
		for _, item := range page.Body.Data.List {
			if normalizeNumber(item.Number) == normalizeNumber(input) {
				return d.client.Numbers.Get(ctx, item.NumberID)
			}
		}
		if !page.Body.HasMore {
			break
		}
		if err := nextCursorProblem(page, seen); err != nil {
			return nil, err
		}
		cursor = *page.Body.NextCursor
		seen[cursor] = true
	}
	return nil, fmt.Errorf("%w: %s in project %s", ErrNumberNotFound, input, d.client.AppID())
}
func normalizeNumber(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || strings.ContainsRune("().-", r) {
			return -1
		}
		return r
	}, s)
}

// nextCursorProblem reports a has_more page whose next cursor is missing or
// already seen: following it would stop early or loop, so it is an API
// contract violation.
func nextCursorProblem[T any](page *platform.Response[platform.Page[T]], seen map[string]bool) error {
	next := page.Body.NextCursor
	if next == nil || *next == "" {
		return platform.ContractViolation(page, errors.New("number page has more results but no next cursor"))
	}
	if seen[*next] {
		return platform.ContractViolation(page, fmt.Errorf("number page repeated next cursor %q", *next))
	}
	return nil
}
