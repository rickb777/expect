package expect

import (
	"io"
	"testing"
)

func TestSimpleTester(t *testing.T) {
	var a, b int

	st := SimpleTester(
		func(v ...any) {
			a++
		},
		func(v ...any) {
			b++
		})

	String("foo").ToBe(st, "bar")
	Error(io.EOF).Not().ToHaveOccurred(st)

	if a != 1 {
		t.Errorf("a = %d; want 1", a)
	}
	if b != 1 {
		t.Errorf("b = %d; want 1", b)
	}
}

func TestMakeInfo_justNumbers(t *testing.T) {
	s := makeInfo(1, 2, 3)
	if s != "1 2 3" {
		t.Errorf("makeInfo(1, 2, 3) returned %s", s)
	}
}

func TestMakeInfo_oneNumber(t *testing.T) {
	s := makeInfo(1)
	if s != "1" {
		t.Errorf("makeInfo(1) returned %s", s)
	}
}

func TestMakeInfo2(t *testing.T) {
	s := makeInfo("foo")
	if s != "foo" {
		t.Errorf("makeInfo(foo) returned %s", s)
	}
}

func TestMakeInfo3(t *testing.T) {
	s := makeInfo("foo %d", 1)
	if s != "foo 1" {
		t.Errorf("makeInfo(foo, 1) returned %s", s)
	}
}

const nl = "\n"

func TestVerbatim(t *testing.T) {
	type Foo struct {
		Yin  string
		yang string
		opt  *string
	}

	type byteSlice []byte
	type octet byte
	var empty []int
	var ps *string
	var m map[string]int
	str := "c"

	for _, tc := range []struct {
		expression string
		value      any
		want       string
	}{
		{"nil", nil, `<nil>` + nl},
		{`nil []int`, empty, `<nil>` + nl},
		{`nil *string`, ps, `<nil>` + nl},
		{`nil map[string]int`, m, `<nil>` + nl},
		{`true`, true, `true` + nl},
		{`1`, 1, `1` + nl},
		{`uint(10)`, uint(10), `10` + nl},
		{`3 + 5i`, 3 + 5i, `(3+5i)` + nl},
		{`float64(1.01)`, float64(1.01), `1.01` + nl},
		{`[]byte("helloµworld")`, []byte("helloµworld"), `[104 101 108 108 111 194 181 119 111 114 108 100]` + nl + `"helloµworld"` + nl},
		{`[]byte{104, 1, 27, 194, 100}`, []byte{104, 1, 27, 194, 100}, `[104 1 27 194 100]` + nl + `[]byte{0x68, 0x1, 0x1b, 0xc2, 0x64}` + nl},
		{`[2]int{2, 4}`, [2]int{2, 4}, `[2]int{2, 4}` + nl},
		{`[]int{}`, []int{}, `[]` + nl},
		{`[]int{1, 2, 3}`, []int{1, 2, 3}, `[]int{1, 2, 3}` + nl},
		{`[]uint16{1, 2, 3}`, []uint16{1, 2, 3}, `[1 2 3]` + nl + `[]uint16{0x1, 0x2, 0x3}` + nl},
		{`[]Foo{{Yin: "a", yang: "b"}, {Yin: "þ", yang: "µ"}}`, []Foo{{Yin: "a", yang: "b"}, {Yin: "þ", yang: "µ"}},
			`[]expect.Foo{{Yin: "a", yang: "b"}, {Yin: "þ", yang: "µ"}}` + nl},
		{`&str`, &str, `c` + nl},
		{`Foo{Yin: "a", yang: "b", opt: &str}`, Foo{Yin: "a", yang: "b", opt: &str}, `expect.Foo{Yin: "a", yang: "b", opt: &"c"}` + nl},
		{`&Foo{Yin: "a", yang: "b", opt: &str}`, &Foo{Yin: "a", yang: "b", opt: &str}, `expect.Foo{Yin: "a", yang: "b", opt: &"c"}` + nl},
		{`byteSlice{'O', 'K'}`, byteSlice{'O', 'K'}, `[79 75]` + nl + `"OK"` + nl},
		{`[]octet{'O', 'K'}`, []octet{'O', 'K'}, `[79 75]` + nl + `"OK"` + nl},
		{`map[string]int{"a": 1, "b": 2}`, map[string]int{"a": 1, "b": 2}, `map[string]int{"a": 1, "b": 2}` + nl},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			if got := verbatim(tc.value); got != tc.want {
				t.Fatalf("verbatim(%s)\ngot  %q\nwant %q", tc.expression, got, tc.want)
			}
		})
	}
}
