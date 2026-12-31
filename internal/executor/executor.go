package executor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/bushmv/H/internal/test"
	"github.com/bushmv/H/internal/test/directives"
)

type Executor struct {
	client http.Client
	Err    ExecutionError
}

func NewExecutor() *Executor {
	return &Executor{
		client: http.Client{},
	}
}

func (e *Executor) Run(tests []*test.Test) ([]*test.TestResult, error) {
	storage := NewStorage()
	results := make([]*test.TestResult, 0, len(tests))
	for _, t := range tests {
		if err := Substitute(t, storage.vars); err != nil {
			return nil, err
		}
		req, err := HttpRequestFromTest(t)
		if err != nil {
			return nil, err
		}
		now := time.Now()
		resp, err := e.client.Do(req)
		elapsed := time.Since(now)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		result, err := handleResponse(resp, t, storage)
		result.Elapsed = elapsed
		results = append(results, result)
		storage.SetJson(nil)
	}
	return results, nil
}

func Substitute(t *test.Test, env map[string]string) error {
	for _, s := range t.SubstituteList {
		if err := s.Substitute(env); err != nil {
			return err
		}
	}
	return nil
}

func HttpRequestFromTest(test *test.Test) (*http.Request, error) {
	URL, err := url.Parse(test.Request.URL)
	if err != nil {
		err := fmt.Errorf("invalid url")
		return nil, NewExecutionError(err, test.Request.Source, "")
	}
	req := &http.Request{
		URL:    URL,
		Method: test.Request.Method,
		Header: make(http.Header, 0),
	}
	if test.Body != nil {
		req.Body = io.NopCloser(test.Body.Content)
	}
	for _, header := range test.Headers {
		req.Header.Add(header.Key, header.Value)
	}
	return req, nil
}

func handleResponse(res *http.Response, t *test.Test, storage *Storage) (*test.TestResult, error) {
	saveResponse(res, storage)
	result := test.NewTestResult(t.Request.Method, t.Request.URL, res.Status)
	prints, _ := addPrintsToResult(t, storage)
	result.Prints = prints
	assertResults, _ := CheckAsserts(t, storage)
	result.Passed = verdict(assertResults)
	result.AssertResults = assertResults
	captures, _ := CaptureVariables(t, storage)
	result.Captures = captures
	return result, nil
}

func saveResponse(res *http.Response, storage *Storage) error {
	storage.SetCode(res.StatusCode)
	storage.SetStatus(res.Status)
	storage.SetHeaders(res.Header)
	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if json.Valid(bodyBytes) {
		var jsonData map[string]any
		if err := json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&jsonData); err != nil {
			return err
		}
		storage.SetJson(jsonData)
	}
	return nil
}

func addPrintsToResult(t *test.Test, storage *Storage) ([]*directives.Print, error) {
	prints := make([]*directives.Print, 0, len(t.Prints))
	for _, print := range t.Prints {
		what := print.What
		value, err := storage.Get(what)
		if err != nil {
			print.Err = err
		} else {
			print.Value = value
		}
		prints = append(prints, print)
	}
	return prints, nil
}

func CheckAsserts(t *test.Test, storage *Storage) ([]*directives.Assert, error) {
	results := make([]*directives.Assert, 0, len(t.Asserts))
	for _, assert := range t.Asserts {
		switch assert.Type {
		case directives.EqualAssertType:
			value, err := storage.Get(assert.What)
			assert.Err = err
			if err == nil {
				assert.Actual = value
				if assert.Expected == assert.Actual {
					assert.Result = directives.AssertResultPassed
				} else {
					assert.Result = directives.AssertResultFailed
					t.Passed = false
				}
			}
			results = append(results, assert)
		}
	}
	return results, nil
}

func verdict(asserts []*directives.Assert) bool {
	for _, assert := range asserts {
		if assert.Result != directives.AssertResultPassed {
			return false
		}
	}
	return true
}

func CaptureVariables(t *test.Test, storage *Storage) ([]*directives.Capture, error) {
	captures := make([]*directives.Capture, 0, len(t.Captures))
	for _, capture := range t.Captures {
		value, err := storage.Get(capture.What)
		if err != nil {
			capture.Err = err
		}
		storage.SetVariable(capture.Name, value)
		capture.Value = value
		captures = append(captures, capture)
	}
	return captures, nil
}
