// Package spans joins recording segments into continuous time spans for the timeline.
package spans

import (
	"slices"
	"time"
)

// DefaultTolerance is the largest gap between segments that still joins them into one span.
const DefaultTolerance = time.Second

// Segment is one recording segment with its start time and length.
type Segment struct {
	Start    time.Time
	Duration time.Duration
}

// Span is a continuous run of segments.
type Span struct {
	Start    time.Time
	End      time.Time
	Segments int
}

// Join groups segments into continuous spans. A segment joins the current span
// when it starts no later than the span end plus tolerance. The input is not modified.
func Join(segments []Segment, tolerance time.Duration) []Span {
	spans := []Span{}
	if len(segments) == 0 {
		return spans
	}

	sorted := slices.Clone(segments)
	slices.SortFunc(sorted, compareStart)

	if tolerance < 0 {
		tolerance = 0
	}

	for _, seg := range sorted {
		end := seg.Start.Add(max(seg.Duration, 0))
		if len(spans) > 0 && !seg.Start.After(spans[len(spans)-1].End.Add(tolerance)) {
			extend(&spans[len(spans)-1], end)
			continue
		}
		spans = append(spans, Span{Start: seg.Start, End: end, Segments: 1})
	}
	return spans
}

// compareStart orders segments by start time.
func compareStart(a, b Segment) int {
	return a.Start.Compare(b.Start)
}

// extend adds a segment ending at end to the span, keeping the latest end.
func extend(s *Span, end time.Time) {
	if end.After(s.End) {
		s.End = end
	}
	s.Segments++
}
