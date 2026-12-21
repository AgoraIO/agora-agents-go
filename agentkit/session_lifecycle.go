package agentkit

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

// lifecycleStatus maps a server status to the local one. Statuses this SDK does
// not know are returned as sent; an empty status uses fallback. A server "idle"
// session exists but isn't running yet, so it maps to starting: a local idle
// means that nothing was started.
func lifecycleStatus(status string, fallback AgentSessionLifecycle) AgentSessionLifecycle {
	switch strings.ToLower(status) {
	case "":
		return fallback
	case "idle", "starting":
		return StatusStarting
	case "running":
		return StatusRunning
	case "stopping":
		return StatusStopping
	case "stopped":
		return StatusStopped
	case "failed", "error":
		return StatusError
	default:
		return AgentSessionLifecycle(status)
	}
}

// sessionEnded reports whether a server status is terminal.
func sessionEnded(status string) bool {
	switch strings.ToLower(status) {
	case "stopped", "failed", "error":
		return true
	default:
		return false
	}
}

// stopErrorStatus reports the state behind a rejected stop. ok is true when the
// rejection means the session has already ended or is already stopping.
func stopErrorStatus(err error) (status AgentSessionLifecycle, ok bool) {
	var apiErr *platform.APIError
	if !errors.As(err, &apiErr) {
		return StatusError, false
	}
	switch {
	case isSessionNotFound(apiErr), apiErr.StatusCode == http.StatusConflict && apiErr.Reason == "TaskNotRunning":
		return StatusStopped, true
	case apiErr.StatusCode == http.StatusConflict && apiErr.Reason == "TaskConflict":
		return StatusStopping, true
	default:
		return StatusError, false
	}
}

// isSessionNotFound excludes other 404s, such as an unknown route on a wrong
// base URL, which say nothing about the session.
func isSessionNotFound(err *platform.APIError) bool {
	return err.StatusCode == http.StatusNotFound && (err.Reason == "" || err.Reason == "TaskNotFound")
}

// startMayHaveSucceeded reports whether a failed start could still have created
// a session: no response arrived, the gateway gave up, or a 2xx was unusable.
func startMayHaveSucceeded(err error) bool {
	if errors.Is(err, platform.ErrConnection) {
		return true
	}
	var apiErr *platform.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr.StatusCode {
	case http.StatusRequestTimeout, http.StatusInternalServerError, http.StatusBadGateway, http.StatusGatewayTimeout:
		return true
	default:
		return apiErr.StatusCode < 300
	}
}

// beginV3Start reserves the handle for a new start. When the previous session
// may still be active, it asks the API first. It returns the previous session
// ID, which the caller restores if the start fails.
func (s *AgentSession) beginV3Start(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.idempotencyKey != "" && s.startSucceeded {
		return "", invalidV3("agentkit: a session handle cannot reuse its IdempotencyKey after a successful start; create a new handle with a new key")
	}
	startable := s.status == StatusIdle || s.status == StatusStopped || s.status == StatusError || s.status == StatusStopping
	if s.v3WritePending || !startable {
		return "", invalidV3f("cannot start session in %s state", s.status)
	}
	if s.phoneStartUncertain && s.idempotencyKey == "" {
		return "", invalidV3("agentkit: the previous attempt may have placed this call, so it was not dialed again. List sessions to check. To make retries safe, create the call with an IdempotencyKey")
	}
	previousID := s.agentID
	uncertain := s.status == StatusStopping || s.status == StatusError
	if previousID != "" && !s.v3Ended && uncertain {
		s.v3WritePending = true
		s.v3Revision++
		err := func() error {
			s.mu.Unlock()
			defer s.mu.Lock()
			return s.checkPreviousSession(ctx, previousID)
		}()
		if err != nil {
			s.v3WritePending = false
			s.v3Revision++
			return "", err
		}
	}
	if s.generatedRTCToken && s.refreshRTCToken && s.idempotencyKey == "" {
		s.token = ""
		s.refreshRTCToken = false
	}
	s.status = StatusStarting
	s.agentID = ""
	s.v3Revision++
	s.v3WritePending = true
	return previousID, nil
}

// checkPreviousSession returns nil when a new start may proceed.
func (s *AgentSession) checkPreviousSession(ctx context.Context, id string) error {
	if s.v3Sessions == nil {
		return misconfiguredV3("agentkit: v3 sessions client is required")
	}
	response, err := s.v3Sessions.Get(ctx, id)
	if err != nil {
		var apiErr *platform.APIError
		if errors.As(err, &apiErr) && isSessionNotFound(apiErr) {
			s.markPreviousEnded()
			return nil
		}
		if ctx.Err() != nil {
			return err
		}
		if s.telephony != nil {
			return &platform.ValidationError{Message: "agentkit: could not confirm that session " + id + " has ended, so the call was not dialed again; retry, call Stop again, or create a new session", Err: err}
		}
		// The API rejects a second agent with the same channel and UID, so an
		// RTC start is safe without this answer.
		return nil
	}
	if sessionEnded(response.Body.Status) {
		s.markPreviousEnded()
		return nil
	}
	s.mu.Lock()
	s.status = lifecycleStatus(response.Body.Status, s.status)
	s.mu.Unlock()
	return invalidV3f("session %s is still active (%s); call Stop again, retry after it ends, or create a new session", id, response.Body.Status)
}

// activeV3Session returns the session ID and client for an action such as speak
// or update. A session that is still starting is allowed: the API decides
// whether it's ready and otherwise returns 409 TaskNotRunning.
func (s *AgentSession) activeV3Session(action string) (string, *platform.SessionsClient, error) {
	s.mu.RLock()
	id, status := s.agentID, s.status
	s.mu.RUnlock()
	if id == "" || status != StatusRunning && status != StatusStarting {
		return "", nil, invalidV3f("cannot %s in %s state", action, status)
	}
	if s.v3Sessions == nil {
		return "", nil, misconfiguredV3("agentkit: v3 sessions client is required")
	}
	return id, s.v3Sessions, nil
}

func (s *AgentSession) markPreviousEnded() {
	s.mu.Lock()
	s.v3Ended = true
	s.mu.Unlock()
}

func (s *AgentSession) failV3Start(previousID string, err error) {
	s.mu.Lock()
	s.agentID = previousID
	s.status = StatusError
	s.phoneStartUncertain = s.telephony != nil && startMayHaveSucceeded(err)
	s.v3WritePending = false
	s.v3Revision++
	s.mu.Unlock()
	s.emit("error", err)
}

func (s *AgentSession) stopV3(ctx context.Context) error {
	s.mu.Lock()
	if s.status == StatusIdle || s.v3WritePending || s.v3Ended {
		status := s.status
		s.mu.Unlock()
		return invalidV3f("cannot stop session in %s state", status)
	}
	if s.agentID == "" {
		s.mu.Unlock()
		return invalidV3("no agent_session_id available")
	}
	if s.v3Sessions == nil {
		s.mu.Unlock()
		return misconfiguredV3("agentkit: v3 sessions client is required")
	}
	s.status = StatusStopping
	s.v3Revision++
	s.v3WritePending = true
	id := s.agentID
	s.mu.Unlock()

	status := StatusStopping
	response, err := s.v3Sessions.Stop(ctx, id)
	if err != nil {
		var settled bool
		if status, settled = stopErrorStatus(err); settled {
			err = nil
		}
	} else if sessionEnded(response.Body.Status) {
		status = lifecycleStatus(response.Body.Status, StatusStopped)
	}

	s.mu.Lock()
	s.status = status
	s.v3Ended = err == nil && status != StatusStopping
	s.v3WritePending = false
	s.v3Revision++
	s.mu.Unlock()
	if err != nil {
		s.emit("error", err)
		return err
	}
	s.emit("stopped", map[string]string{"agent_session_id": id})
	return nil
}
