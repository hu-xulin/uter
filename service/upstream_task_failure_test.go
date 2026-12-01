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
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClassifyUpstreamTaskFailure(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"nil is unclassified", nil, ""},
		{"lock contention", errors.New("uterapi upstream sync is already running"), "TASK_LOCKED"},
		{"timeout", errors.New("context deadline exceeded"), "UPSTREAM_TIMEOUT"},
		{"auth", errors.New("upstream returned 401 unauthorized"), "UPSTREAM_AUTH"},
		{"rate limit", errors.New("HTTP 429 rate limit"), "UPSTREAM_RATE_LIMIT"},
		{"unknown", errors.New("something unexpected"), "TASK_FAILED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, classifyUpstreamTaskFailure(tc.err))
		})
	}
}

func TestReportUpstreamTaskFailure(t *testing.T) {
	assert.False(t, reportUpstreamTaskFailure("uterapi", nil), "success must not be reported as a failure")
	assert.True(t, reportUpstreamTaskFailure("generic", errors.New("boom")))
}

func TestJoinUpstreamTaskErrors(t *testing.T) {
	a := errors.New("channel 1 failed")
	b := errors.New("channel 2 failed")
	joined := joinUpstreamTaskErrors(a, b)
	assert.Error(t, joined)
	assert.ErrorIs(t, joined, a)
	assert.ErrorIs(t, joined, b)
}
