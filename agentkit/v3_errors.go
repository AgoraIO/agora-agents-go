package agentkit

import (
	"fmt"

	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

// AgentKit paths that call v3 report local failures with the v3 error
// taxonomy, so errors.Is(err, platform.ErrValidation) and
// errors.Is(err, platform.ErrConfiguration) work across both layers. Messages keep
// the "agentkit: " prefix.

func invalidV3(message string) error { return &platform.ValidationError{Message: message} }

func invalidV3f(format string, args ...any) error {
	return &platform.ValidationError{Message: fmt.Sprintf(format, args...)}
}

func invalidV3Cause(message string, cause error) error {
	return &platform.ValidationError{Message: message, Err: cause}
}

func misconfiguredV3(message string) error { return &platform.ConfigurationError{Message: message} }
