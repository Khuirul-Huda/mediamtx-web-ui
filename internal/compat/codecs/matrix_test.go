//go:build codecmatrix

package codecs

import (
	"fmt"
	"sync"
	"testing"
)

// TestCodecMatrixThroughMediaMTX publishes every combo over every protocol, then records what MediaMTX did with it.
// Each run is a subtest, bounded by -parallel. The test fails on a harness error or when a later stage
// contradicts an earlier one; a stage that simply does not work for a codec is recorded in the table.
func TestCodecMatrixThroughMediaMTX(t *testing.T) {
	srv := startServer(t)
	results := newResultSet()
	t.Cleanup(func() { fmt.Println(renderTable(results.ordered(Combos()))) })
	for _, protocol := range Protocols {
		t.Run(protocol.ID, func(t *testing.T) {
			for _, combo := range protocolCombos(protocol) {
				t.Run(combo.trackID(), func(t *testing.T) {
					t.Parallel()
					results.put(runCombo(t, srv, combo))
				})
			}
		})
	}
}

// resultSet collects the runs from parallel subtests.
type resultSet struct {
	mu     sync.Mutex
	byPath map[string]runResult
}

// newResultSet returns an empty resultSet.
func newResultSet() *resultSet {
	return &resultSet{byPath: map[string]runResult{}}
}

// put stores the result of one run under its path name.
func (s *resultSet) put(r runResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byPath[r.Combo.PathName()] = r
}

// ordered returns the stored results in the order of combos, skipping runs that never reported.
func (s *resultSet) ordered(combos []Combo) []runResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []runResult
	for _, c := range combos {
		if r, ok := s.byPath[c.PathName()]; ok {
			out = append(out, r)
		}
	}
	return out
}
