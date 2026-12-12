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

func TestVerbatim(t *testing.T) {
	s := verbatim(nil)
	if s != "<nil>\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim("hello")
	if s != "hello\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim(true)
	if s != "true\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim(1)
	if s != "1\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim(uint(10))
	if s != "10\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim(3 + 5i)
	if s != "(3+5i)\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim(float64(1.01))
	if s != "1.01\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim([]byte("helloµworld"))
	if s != "[104 101 108 108 111 194 181 119 111 114 108 100]\n\"helloµworld\"\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim([]byte{104, 1, 27, 194, 100})
	if s != "[104 1 27 194 100]\n[]byte{0x68, 0x1, 0x1b, 0xc2, 0x64}\n" {
		t.Errorf("got %s", s)
	}

	var empty []int
	s = verbatim(empty)
	if s != "<nil>\n" {
		t.Errorf("got %s", s)
	}

	var ps *string
	s = verbatim(ps)
	if s != "<nil>\n" {
		t.Errorf("got %s", s)
	}

	var m map[string]int
	s = verbatim(m)
	if s != "<nil>\n" {
		t.Errorf("got %s", s)
	}

	a := [2]int{2, 4}
	s = verbatim(a)
	if s != "[2]int{2, 4}\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim([]int{})
	if s != "[]\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim([]int{1, 2, 3})
	if s != "[]int{1, 2, 3}\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim([][]int{{}, {1}, {2, 3}})
	if s != "[][]int{{}, {1}, {2, 3}}\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim([]uint16{1, 2, 3})
	if s != "[1 2 3]\n[]uint16{0x1, 0x2, 0x3}\n" {
		t.Errorf("got %s", s)
	}

	s = verbatim([]Foo{{Yin: "a", yang: "b"}, {Yin: "c", yang: "d"}})
	if s != `[]expect.Foo{{Yin: "a", yang: "b"}, {Yin: "c", yang: "d"}}`+nl {
		t.Errorf("got %s", s)
	}

	s = verbatim(map[string]int{"a": 1, "b": 2})
	if s != `map[string]int{"a": 1, "b": 2}`+nl {
		t.Errorf(`got %s`, s)
	}

	opt := "c"
	s = verbatim(&opt)
	if s != "c\n" {
		t.Errorf(`got %s`, s)
	}

	s = verbatim(Foo{Yin: "a", yang: "b", opt: &opt})
	if s != `expect.Foo{Yin: "a", yang: "b", opt: &"c"}`+nl {
		t.Errorf(`got %s`, s)
	}
}

const nl = "\n"

type Foo struct {
	Yin  string
	yang string
	opt  *string
}

func TestVerbatimByteSequences(t *testing.T) {
	type byteSlice []byte
	type octet byte
	for _, tc := range []struct {
		name  string
		value any
		want  string
	}{
		{"byte array", [2]byte{'O', 'K'}, "[79 75]\n[2]uint8{0x4f, 0x4b}\n"},
		{"named byte slice", byteSlice{'O', 'K'}, "[79 75]\n\"OK\"\n"},
		{"named byte elements", []octet{'O', 'K'}, "[79 75]\n\"OK\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := verbatim(tc.value); got != tc.want {
				t.Fatalf("verbatim(%T) = %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}
