package directives

const (
	AssertResultUnknown = iota
	AssertResultPassed
	AssertResultFailed
)

const (
	EqualAssertType = iota
)

type Assert struct {
	Result   int
	Type     int
	What     string
	Expected string
	Actual   string
	Err      error
	Source
	substitutor
}

func NewAssert(atype int, what string, expected string, source Source) *Assert {
	return &Assert{
		Result:   AssertResultUnknown,
		Type:     atype,
		What:     what,
		Expected: expected,
		Actual:   "",
		Err:      nil,
		Source:   source,
	}
}

func (a *Assert) Substitute(env map[string]string) error {
	whatValue, err := a.substitute(a.What, env)
	if err != nil {
		return err
	}
	expectedValue, err := a.substitute(a.Expected, env)
	if err != nil {
		return err
	}
	a.What = whatValue
	a.Expected = expectedValue
	return nil
}
