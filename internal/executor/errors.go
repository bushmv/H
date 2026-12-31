package executor

import (
	"fmt"

	"github.com/bushmv/H/internal/test/directives"
)

type ExecutionError struct {
	Cause error
	directives.Source
	RequestInfo string
}

func NewExecutionError(cause error, source directives.Source, requestInfo string) *ExecutionError {
	return &ExecutionError{
		Cause:       cause,
		Source:      source,
		RequestInfo: requestInfo,
	}
}

func (e *ExecutionError) Error() string {
	return fmt.Sprintf("%s\nExecution error: %v (%s:%d: %s)\n", e.RequestInfo, e.Cause, e.Filename, e.LineNumber, e.Raw)
}
