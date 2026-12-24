package generation

import "fmt"

// StopError is a Claude call that ended without a complete answer: cut off at
// its max_tokens limit, or refused. Whatever content came with it must not be
// used, since a partial answer can decode into a result that looks complete.
type StopError struct {
	Step    string // what the call was doing, e.g. "Cover Letter drafting"
	Input   string // what the user can change, e.g. "the Job Description"
	Refused bool   // false means cut off
}

func (e *StopError) Error() string {
	if e.Refused {
		return fmt.Sprintf("Claude refused to answer during %s. Check %s for content it may decline, then try again.", e.Step, e.Input)
	}
	return fmt.Sprintf("Claude's answer was cut off during %s: it reached the length limit. Shorten %s and try again.", e.Step, e.Input)
}
