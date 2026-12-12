package expect

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"

	gocmp "github.com/google/go-cmp/cmp"
)

// Tester reports test errors and failures. Notably, [testing.T] implements this interface.
type Tester interface {
	Error(args ...any)
	Fatal(args ...any)
}

type helper interface {
	Helper()
}

// JustLogIt is a tester that calls log.Fatalf on all test errors and failures.
var JustLogIt = SimpleTester(log.Fatal, log.Fatal)

// SimpleTester is a tester that calls errorf on test errors and fatalf on test failures.
func SimpleTester(errorFn, fatalFn func(v ...any)) Tester {
	return &simpleTester{errorFn: errorFn, fatalFn: fatalFn}
}

type simpleTester struct {
	errorFn, fatalFn func(v ...any)
}

func (c *simpleTester) Error(args ...any) {
	c.errorFn(args...)
}

func (c *simpleTester) Fatal(args ...any) {
	c.fatalFn(args...)
}

//-------------------------------------------------------------------------------------------------

type assertion struct {
	info              string
	otherActual       []any
	not               bool
	passes            int
	actualDescription string
	actualSeparator   bool
	moreMessages      []string
}

func (a *assertion) describeActual(message string, args ...any) {
	a.actualDescription = fmt.Sprintf(message, args...)
	a.actualSeparator = false
}

func (a *assertion) describeActualExpected1(message string, args ...any) {
	expected := fmt.Sprintf("Expected%s ", preS(a.info))
	a.actualDescription = expected + fmt.Sprintf(message, args...)
	a.actualSeparator = false
}

func (a *assertion) describeActualExpectedM(message string, args ...any) {
	expected := fmt.Sprintf("Expected%s ", preS(a.info))
	a.actualDescription = expected + fmt.Sprintf(message, args...)
	a.actualSeparator = true
}

func (a *assertion) addExpectation(message string, args ...any) {
	a.moreMessages = append(a.moreMessages, fmt.Sprintf(message, args...))
}

func (a *assertion) applyAll(t Tester) {
	if t != nil && a.passes == 0 {
		if h, ok := t.(helper); ok {
			h.Helper()
		}

		as := ""
		if a.actualSeparator {
			as = "――― "
		}

		if a.not {
			t.Error(a.actualDescription + join(as+"not ", a.moreMessages, "\n――― and not "))
		} else {
			t.Error(a.actualDescription + join(as, a.moreMessages, "\n――― or "))
		}
	}
}

//-------------------------------------------------------------------------------------------------

func join(before string, messages []string, separator string) string {
	if len(messages) == 0 {
		return ""
	}
	return before + strings.Join(messages, separator)
}

//-------------------------------------------------------------------------------------------------

func (a *assertion) allOtherArgumentsMustNotBeError(t Tester) {
	if a != nil {
		if h, ok := t.(helper); ok {
			h.Helper()
		}

		for i, o := range a.otherActual {
			switch o.(type) {
			case error:
				t.Fatal(fmt.Sprintf("Expected%s not to pass a non-nil error but got error parameter %d ―――\n%v\n",
					preS(a.info), i+2, o))
			}
		}
	}
}

//=================================================================================================

const incorrectTestConjunction = "Incorrect test conjunction.\n" +
	"――― Only the last assertion should have a non-nil tester.\n" +
	"――― Use nil for the preceding assertions."

//=================================================================================================

func makeInfo(info any, other ...any) string {
	format, isString := info.(string)

	if len(other) == 0 {
		if isString {
			return format
		} else {
			return fmt.Sprintf("%v", info)
		}
	}

	if isString {
		return fmt.Sprintf(format, other...)
	}

	args := append([]any{info}, other...)
	return fmt.Sprint(args...)
}

func prefix(pfx, s string) string {
	if s == "" {
		return ""
	}
	return pfx + s
}

func preS(s string) string {
	return prefix(" ", s)
}

func notS(not bool) string {
	if not {
		return "not "
	}
	return ""
}

func verbatim(v any) string {
	if v == nil {
		return "<nil>\n"
	}

	return reflectValueAsString(reflect.ValueOf(v)) + "\n"
}

func reflectValueAsString(r reflect.Value) string {
	k0 := r.Kind()

	if isBuiltIn(k0) {
		return fmt.Sprintf("%v", r)
	}

	switch k0 {
	case reflect.Interface, reflect.Pointer, reflect.UnsafePointer:
		if r.IsNil() {
			return "<nil>"
		}
		return reflectValueAsString(r.Elem())

	case reflect.Slice:
		if r.IsNil() {
			return "<nil>"
		}
		return reflectSliceAsString(r)

	case reflect.Array:
		return reflectSliceAsString(r)

	case reflect.Struct:
		return gocmpDiffAsVerbatimString(r.Interface())

	case reflect.Map:
		if r.IsNil() {
			return "<nil>"
		}
		return gocmpDiffAsVerbatimString(r.Interface())
	}

	return fmt.Sprintf("%+v", r.Interface())
}

func reflectSliceAsString(r reflect.Value) string {
	if r.Len() == 0 {
		return "[]"
	}
	v := r.Interface()
	k1 := r.Index(0).Kind()
	// special cases for unsigned values: it may help to show two representations
	switch k1 {
	case reflect.Uint8:
		if r.Kind() == reflect.Slice && utf8.Valid(r.Bytes()) {
			return fmt.Sprintf("%+v\n%q", v, v)
		}
		return fmt.Sprintf("%+v\n%#v", v, v)
	case reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return fmt.Sprintf("%+v\n%#v", v, v)
	}
	return gocmpDiffAsVerbatimString(v)
}

type private struct{}

func gocmpDiffAsVerbatimString(v any) string {
	// this uses gocmp.Diff just as a value renderer because it is rather good
	s := gocmp.Diff(private{}, v, DefaultOptions())
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "+") {
			r1 := strings.TrimLeftFunc(line[1:], unicode.IsSpace)
			return strings.TrimRight(r1, ",")
		}
	}
	return ""
}

func isBuiltIn(k reflect.Kind) bool {
	return (k >= reflect.Bool && k <= reflect.Complex128) || k == reflect.String
}

//-------------------------------------------------------------------------------------------------

func findFirstRuneDiff(a, b []rune) (diff, line, column int) {
	line = 1
	column = 1
	shortest := min(len(a), len(b))
	for i := 0; i < shortest; i++ {
		if a[i] != b[i] {
			return i, line, column
		}
		column++
		if a[i] == '\n' {
			line++
			column = 1
		}
	}
	return math.MinInt, math.MinInt, math.MinInt
}
