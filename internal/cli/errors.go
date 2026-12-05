package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/djyde/vibetoken-cli/internal/config"
	"github.com/djyde/vibetoken-cli/internal/gen"
	"github.com/djyde/vibetoken-cli/internal/httpx"
)

// Exit codes. They are part of the CLI's contract for scripts and agents.
const (
	ExitOK                 = 0
	ExitError              = 1
	ExitUsage              = 2
	ExitAuth               = 3
	ExitNotFound           = 4
	ExitRateLimited        = 5
	ExitInsufficientCredit = 6
	ExitGenerationFailed   = 7
	ExitWaitTimeout        = 8
	ExitNetwork            = 9
	ExitInterrupted        = 130
)

func usageErr(err error) error { return &gen.UsageError{Msg: err.Error()} }

func usagef(format string, args ...any) error { return gen.Usagef(format, args...) }

// authError reports a missing credential before any request is sent.
type authError struct{ msg string }

func (e *authError) Error() string { return e.msg }

// generationFailedError reports a task that finished with status failed.
type generationFailedError struct{ task *gen.Task }

func (e *generationFailedError) Error() string {
	msg := e.task.Error
	if msg == "" {
		msg = "no error message"
	}
	return fmt.Sprintf("task %s failed: %s", e.task.ID, msg)
}

// waitTimeoutError reports a wait that ended before the task finished.
type waitTimeoutError struct {
	id          string
	interrupted bool
}

func (e *waitTimeoutError) Error() string {
	why := "timed out waiting for"
	if e.interrupted {
		why = "stopped waiting for"
	}
	return fmt.Sprintf("%s task %s; it keeps running on the provider. Resume with: %s task wait %s", why, e.id, config.App, e.id)
}

func exitCode(err error) int {
	var (
		ue  *gen.UsageError
		ae  *httpx.APIError
		aue *authError
		ne  *httpx.NetworkError
		gfe *generationFailedError
		wte *waitTimeoutError
	)
	switch {
	case errors.As(err, &wte):
		if wte.interrupted {
			return ExitInterrupted
		}
		return ExitWaitTimeout
	case errors.Is(err, context.Canceled):
		return ExitInterrupted
	case errors.As(err, &ue), isCobraUsageError(err):
		return ExitUsage
	case errors.As(err, &aue):
		return ExitAuth
	case errors.As(err, &gfe):
		return ExitGenerationFailed
	case errors.As(err, &ae):
		switch {
		case ae.Status == http.StatusUnauthorized || ae.Status == http.StatusForbidden:
			return ExitAuth
		case ae.Status == http.StatusNotFound:
			return ExitNotFound
		case ae.Status == http.StatusTooManyRequests:
			return ExitRateLimited
		case ae.Status == http.StatusPaymentRequired || ae.Code == "insufficient_quota":
			return ExitInsufficientCredit
		case ae.Status == http.StatusBadRequest || ae.Status == http.StatusUnprocessableEntity:
			return ExitUsage
		}
		return ExitError
	case errors.As(err, &ne), errors.Is(err, context.DeadlineExceeded):
		return ExitNetwork
	}
	return ExitError
}

// isCobraUsageError matches argument errors cobra returns without a type.
func isCobraUsageError(err error) bool {
	msg := err.Error()
	for _, p := range []string{"required flag(s)", "unknown command", "unknown flag", "unknown shorthand flag", "invalid argument", "flag needs an argument", "accepts ", "requires at least"} {
		if strings.HasPrefix(msg, p) {
			return true
		}
	}
	return false
}

func (a *App) reportError(err error) int {
	if errors.Is(err, httpx.ErrDryRun) {
		return ExitOK
	}
	code := exitCode(err)
	if a.printer != nil && a.printer.IsJSON() {
		body := map[string]any{"message": err.Error(), "exit_code": code}
		var ae *httpx.APIError
		if errors.As(err, &ae) {
			body["status"] = ae.Status
			for k, v := range map[string]string{"type": ae.Type, "code": ae.Code, "request_id": ae.RequestID} {
				if v != "" {
					body[k] = v
				}
			}
		}
		var gfe *generationFailedError
		if errors.As(err, &gfe) {
			body["task"] = gfe.task
		}
		var wte *waitTimeoutError
		if errors.As(err, &wte) {
			body["task_id"] = wte.id
		}
		enc := json.NewEncoder(a.Err)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(map[string]any{"error": body})
		return code
	}
	fmt.Fprintf(a.Err, "error: %v\n", err)
	if hint := hintFor(err); hint != "" {
		fmt.Fprintf(a.Err, "hint: %s\n", hint)
	}
	return code
}

func hintFor(err error) string {
	var ae *httpx.APIError
	var ne *httpx.NetworkError
	switch {
	case errors.As(err, &ne) && !ne.Retried:
		return "the provider may have accepted the request anyway; check its dashboard before submitting again, or you may be charged twice"
	case !errors.As(err, &ae):
		return ""
	case ae.Status == http.StatusUnauthorized || ae.Status == http.StatusForbidden:
		return "check the provider's API key: " + config.App + " provider login <name>"
	case ae.Status == http.StatusPaymentRequired:
		return "top up your balance with the provider"
	case ae.Status == http.StatusTooManyRequests:
		return "rate limited; wait and retry"
	case ae.Status == http.StatusBadRequest || ae.Status == http.StatusUnprocessableEntity:
		return "see what the model accepts: " + config.App + " models show <provider>:<model>"
	}
	return ""
}
