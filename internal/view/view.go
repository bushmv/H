package view

import (
	"fmt"

	"github.com/bushmv/H/internal/test"
	"github.com/bushmv/H/internal/test/directives"
)

type View struct {
}

func NewView() *View {
	return &View{}
}

func (r *View) Show(results []*test.TestResult) {
	total, passed := 0, 0
	n := len(results)
	for i, result := range results {
		showRequestInfo(i+1, n, result)
		showCapture(result.Captures)
		showPrints(result.Prints)
		showAsserts(result.AssertResults)
		fmt.Println()
		total++
		if result.Passed {
			passed++
		}
	}
	showSummary(passed, total)
}

func showRequestInfo(i int, n int, result *test.TestResult) {
	color := green
	if !result.Passed {
		color = red
	}
	fmt.Printf("%s[%d/%d] %s %s %s(%s) %s%s\n", color, i, n, result.Method, result.URL, gray, result.Status, result.Elapsed, reset)
}

func showAsserts(assertResults []*directives.Assert) {
	n := len(assertResults)
	for i, assert := range assertResults {
		switch assert.Type {
		case directives.EqualAssertType:
			showEqualAssert(i, n, assert)
		}
	}
}

func showEqualAssert(i int, n int, assert *directives.Assert) {
	if assert.Result == directives.AssertResultPassed {
		fmt.Printf("    %s! [%d/%d] PASSED %s == %s%s\n", green, i+1, n, assert.What, assert.Actual, reset)
	} else {
		details := assert.Actual
		if details == "" {
			details = assert.Err.Error()
		}
		if details != "" {
			details = "  (" + details + ")"
		}
		fmt.Printf("    %s! [%d/%d] FAILED %s == %s%s\n", red, i+1, n, assert.What, assert.Expected, details)
	}

}

func showPrints(prints []*directives.Print) {
	for _, print := range prints {
		if print.Err != nil {
			fmt.Printf("    > %s: %s  %s%s%s\n", print.What, print.What, red, print.Err.Error(), reset)
		} else {
			fmt.Printf("    > %s: %s\n", print.What, print.Value)
		}
	}
}

func showCapture(captures []*directives.Capture) {
	for _, capture := range captures {
		if capture.Err != nil {
			fmt.Printf("    %s& %s = %s  %s%s [%s:%d]%s\n", gray, capture.Name, capture.What, red, capture.Err.Error(), capture.Filename, capture.LineNumber, reset)
			// fmt.Printf("        error: %s\n", capture.Err.Error())
		} else {
			fmt.Printf("    %s& %s = %s%s\n", gray, capture.Name, capture.Value, reset)
		}
	}
}

func showSummary(passed int, total int) {
	fmt.Printf("\ntotal: %d, passed: %d [%.2f%%]\n", total, passed, float64(passed)*100.0/float64(total))
}
