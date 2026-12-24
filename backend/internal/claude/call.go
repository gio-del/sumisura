package claude

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/gio-del/sumisura/backend/internal/generation"
)

const (
	inputJobDescription = "the Job Description"
	inputCVText         = "the pasted CV text"
)

// send is the only place that calls the Messages API (a test enforces it). It
// records the call's usage first, since a cut-off or refused answer is billed
// too, then turns those two stop reasons into a *generation.StopError so no
// call site can decode a partial answer. step and input name the call and
// what to shorten in that error.
func (c *Client) send(ctx context.Context, callType, step, input string, params anthropic.MessageNewParams) (*anthropic.Message, error) {
	message, err := c.api.Messages.New(ctx, params)
	if err != nil {
		return nil, err
	}
	c.recordUsage(callType, message.Model, message.Usage, message.Usage.ServerToolUse.WebSearchRequests)

	switch message.StopReason {
	case anthropic.StopReasonMaxTokens, "model_context_window_exceeded":
		return nil, &generation.StopError{Step: step, Input: input}
	case anthropic.StopReasonRefusal:
		return nil, &generation.StopError{Step: step, Input: input, Refused: true}
	}
	return message, nil
}
