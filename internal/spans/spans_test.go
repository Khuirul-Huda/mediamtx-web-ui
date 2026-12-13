package spans

import (
	"reflect"
	"testing"
	"time"
)

var base = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func at(sec float64) time.Time {
	return base.Add(time.Duration(sec * float64(time.Second)))
}

func seg(startSec float64, durSec float64) Segment {
	return Segment{Start: at(startSec), Duration: time.Duration(durSec * float64(time.Second))}
}

func ms(n int) time.Duration {
	return time.Duration(n) * time.Millisecond
}

func TestJoinReturnsEmptyNonNilSliceForEmptyInput(t *testing.T) {
	cases := map[string][]Segment{
		"nil":   nil,
		"empty": {},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			got := Join(in, DefaultTolerance)

			if got == nil || len(got) != 0 {
				t.Fatalf("got %#v, want empty non-nil slice", got)
			}
		})
	}
}

func TestJoinSingleSegmentYieldsOneSpan(t *testing.T) {
	in := []Segment{seg(0, 10)}

	got := Join(in, DefaultTolerance)

	want := []Span{{Start: at(0), End: at(10), Segments: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestJoinSegmentsAtTolerance(t *testing.T) {
	cases := []struct {
		name     string
		next     Segment
		tol      time.Duration
		wantSpan int
	}{
		{"two contiguous join", seg(10, 5), DefaultTolerance, 1},
		{"gap 999ms joins at 1s tolerance", Segment{Start: at(10).Add(ms(999)), Duration: time.Second}, time.Second, 1},
		{"gap exactly 1s joins", Segment{Start: at(11), Duration: time.Second}, time.Second, 1},
		{"gap 1.001s splits", Segment{Start: at(11).Add(ms(1))}, time.Second, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			first := seg(0, 10)
			in := []Segment{first, tc.next}

			got := Join(in, tc.tol)

			if len(got) != tc.wantSpan {
				t.Fatalf("got %d spans, want %d: %+v", len(got), tc.wantSpan, got)
			}
		})
	}
}

func TestJoinOverlappingSegmentsJoinAndEndIsMaxEnd(t *testing.T) {
	in := []Segment{seg(0, 10), seg(5, 20), seg(6, 1)}

	got := Join(in, DefaultTolerance)

	want := []Span{{Start: at(0), End: at(25), Segments: 3}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestJoinUnsortedInputIsSortedByStart(t *testing.T) {
	in := []Segment{seg(20, 5), seg(0, 10), seg(10, 10)}

	got := Join(in, DefaultTolerance)

	want := []Span{{Start: at(0), End: at(25), Segments: 3}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestJoinDoesNotModifyInput(t *testing.T) {
	in := []Segment{seg(20, 5), seg(0, 10)}
	snapshot := append([]Segment(nil), in...)

	_ = Join(in, DefaultTolerance)

	if !reflect.DeepEqual(in, snapshot) {
		t.Fatalf("input modified: got %+v, want %+v", in, snapshot)
	}
}

func TestJoinZeroDurationSegmentEndsAtItsStart(t *testing.T) {
	in := []Segment{seg(0, 0)}

	got := Join(in, DefaultTolerance)

	want := []Span{{Start: at(0), End: at(0), Segments: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestJoinNegativeToleranceActsAsZero(t *testing.T) {
	in := []Segment{seg(0, 10), seg(10, 5)}

	got := Join(in, -time.Second)

	if len(got) != 1 {
		t.Fatalf("got %d spans, want 1 (contiguous at zero tolerance): %+v", len(got), got)
	}
}
