package test

import (
	"time"

	"github.com/bushmv/H/internal/test/directives"
)

type TestResult struct {
	Method        string
	URL           string
	Status        string
	Prints        []*directives.Print
	AssertResults []*directives.Assert
	Captures      []*directives.Capture
	Passed        bool
	Elapsed       time.Duration
}

type PrintResult struct {
	What  string
	Value string
}

func NewTestResult(method string, URL string, status string) *TestResult {
	return &TestResult{
		Method:        method,
		URL:           URL,
		Status:        status,
		Prints:        make([]*directives.Print, 0),
		AssertResults: make([]*directives.Assert, 0),
		Captures:      make([]*directives.Capture, 0),
		Passed:        false,
	}
}

type AssertResult struct {
	Passed  bool
	Message string
	Details string
	directives.Source
}

// func NewAssertResult(assert directives.Assertable) *AssertResult {
// 	switch v := assert.(type) {
// 	case *directives.EqualAssert:
// 		return &AssertResult{
// 			Passed:  v.Passed == directives.AssertResultPassed,
// 			Message: v.Message(),
// 			Details: v.Details(),
// 			Source:  v.Source,
// 		}
// 	}
// 	panic("unreachable")
// }
