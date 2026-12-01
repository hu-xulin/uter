/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT WARRANTY OF ANY KIND, either expressed or implied, including
but not limited to the warranties of merchantability, fitness for a
particular purpose and noninfringement. In no event shall the authors or
copyright holders be liable for any claim, damages or other liability,
whether in an action of contract, tort or otherwise, arising from, out of
or in connection with the software or the use or other dealings in the
software.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"errors"
	"strings"

	"github.com/uter-ai/uter/common"
)

// classifyUpstreamTaskFailure assigns a coarse, stable error category to a
// scheduled sync task failure. It keeps task-level observability honest: a
// lock contention is not the same incident as an upstream fetch outage, and
// neither should be reported as a successful cycle.
func classifyUpstreamTaskFailure(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "already running") || strings.Contains(msg, "lock"):
		return "TASK_LOCKED"
	case strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline"):
		return "UPSTREAM_TIMEOUT"
	case strings.Contains(msg, "401") || strings.Contains(msg, "403") || strings.Contains(msg, "unauthorized"):
		return "UPSTREAM_AUTH"
	case strings.Contains(msg, "429") || strings.Contains(msg, "rate limit"):
		return "UPSTREAM_RATE_LIMIT"
	case strings.Contains(msg, "5") && strings.Contains(msg, "http"):
		return "UPSTREAM_SERVER_ERROR"
	default:
		return "TASK_FAILED"
	}
}

// reportUpstreamTaskFailure records a scheduled task's overall error. This is
// intentionally a single choke point so every task entry (Uterapi/Generic and
// any future provider) reports failures consistently. It never mutates price
// state and never turns a failure into success.
func reportUpstreamTaskFailure(provider string, err error) bool {
	if err == nil {
		return false
	}
	category := classifyUpstreamTaskFailure(err)
	common.SysError(common.LogText(
		"scheduled upstream sync task failed: provider=%s category=%s error=%s",
		provider, category, err.Error(),
	))
	return true
}

// joinUpstreamTaskErrors is kept for callers that aggregate several channel
// results into one task-level error without losing any individual failure.
func joinUpstreamTaskErrors(errs ...error) error {
	return errors.Join(errs...)
}
