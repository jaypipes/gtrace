package gtrace

import (
	"cmp"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/samber/lo"
)

const (
	lifetimeSpanName = "__lifetime__"
	upArrow          = `▲`
	downArrow        = `▼`
)

type rank struct {
	place int
	tie   bool
}

type delta struct {
	v    uint64
	sign int8
}

func (d delta) isPositive() bool {
	return d.sign == 1
}

type span struct {
	name     string
	start    time.Time
	end      time.Time
	elapsed  time.Duration
	timeRank rank
	memStart uint64
	memEnd   uint64
	memDelta delta
	memRank  rank
}

func spanFinder(name string) func(span) bool {
	return func(s span) bool {
		return s.name == name
	}
}

type Trace struct {
	sync.RWMutex
	ms    runtime.MemStats
	spans []span
}

// Start begins a new named span in the trace.
func (t *Trace) Start(name string) {
	t.Lock()
	defer t.Unlock()
	runtime.ReadMemStats(&t.ms)
	alloc := t.ms.Alloc
	sp, ok := lo.Find(t.spans, spanFinder(name))
	if !ok {
		sp = span{
			name:     name,
			start:    time.Now(),
			memStart: alloc,
		}
		t.spans = append(t.spans, sp)
	}
}

// End closes a named span in the trace.
func (t *Trace) End(name string) {
	t.Lock()
	defer t.Unlock()
	runtime.ReadMemStats(&t.ms)
	alloc := t.ms.Alloc

	sp, idx, ok := lo.FindIndexOf(t.spans, spanFinder(name))
	if !ok {
		msg := fmt.Sprintf(
			"called Trace.End() on span %q that has not been started.",
			name,
		)
		panic(msg)
	}
	sp.end = time.Now()
	sp.elapsed = sp.end.Sub(sp.start)
	sp.memEnd = alloc
	sp.memDelta = deltaFromVals(sp.memEnd, sp.memStart)
	t.spans[idx] = sp
}

func (t *Trace) PrintSummary() {
	t.End("__lifetime__")
	t.rankSpans()
	t.Lock()
	defer t.Unlock()
	fmt.Println("Trace summary:")
	table := tablewriter.NewWriter(os.Stdout)
	table.SetBorder(true)
	cols := []string{
		"index", "span", "elapsed", "time rank", "start mem", "end mem", "+/- mem", "mem rank",
	}
	table.SetHeader(cols)
	rows := [][]string{}
	for x, span := range t.spans[1:] {
		elapsed := span.elapsed.String()
		start := humanBytes(span.memStart)
		end := humanBytes(span.memEnd)
		timeRankStr := ""
		tr := span.timeRank
		if tr.tie {
			timeRankStr = "T"
		}
		timeRankStr = fmt.Sprintf("%s%d", timeRankStr, tr.place)

		memDelta := span.memDelta
		upDownStr := upArrow
		memDeltaStr := humanBytes(memDelta.v)
		if !memDelta.isPositive() {
			upDownStr = downArrow
		}
		memRankStr := ""
		mr := span.memRank
		if mr.tie {
			memRankStr = "T"
		}
		memRankStr = fmt.Sprintf("%s%d", memRankStr, mr.place)
		row := []string{
			fmt.Sprintf("%d", x),
			span.name,
			elapsed,
			timeRankStr,
			start,
			end,
			fmt.Sprintf("%s %s", upDownStr, memDeltaStr),
			memRankStr,
		}
		rows = append(rows, row)
	}
	table.AppendBulk(rows)
	table.Render()
}

// rankSpans calculates each span's rank in terms of elapsed time and memory
// consumption.
func (t *Trace) rankSpans() {
	t.Lock()
	defer t.Unlock()
	// a map, keyed by the absolute elapsed time that a span took, of span
	// indexes that had that elapsed time duration.
	timeRanks := map[time.Duration][]int{}
	// a map, keyed by the delta between start and end memory, of span indexes
	// that had that memory delta.
	memRanks := map[delta][]int{}
	for x, span := range t.spans[1:] {
		idx := x + 1
		elapsed := span.elapsed
		timeIndexes, ok := timeRanks[elapsed]
		if !ok {
			timeIndexes = []int{}
		}
		timeIndexes = append(timeIndexes, idx)
		timeRanks[elapsed] = timeIndexes
		memDelta := span.memDelta
		memIndexes, ok := memRanks[memDelta]
		if !ok {
			memIndexes = []int{}
		}
		memIndexes = append(memIndexes, idx)
		memRanks[memDelta] = memIndexes
	}
	allElapsed := lo.Keys(timeRanks)
	slices.Sort(allElapsed)
	slices.Reverse(allElapsed)
	for place, elapsed := range allElapsed {
		timeIndexes := timeRanks[elapsed]
		tied := len(timeIndexes) > 1
		for _, idx := range timeIndexes {
			span := t.spans[idx]
			span.timeRank = rank{
				place: place + 1,
				tie:   tied,
			}
			t.spans[idx] = span
		}
	}

	allMemDeltas := lo.Keys(memRanks)
	slices.SortFunc(
		allMemDeltas,
		func(a, b delta) int {
			return cmp.Or(
				cmp.Compare(a.v, b.v),
				cmp.Compare(a.sign, b.sign),
			)
		},
	)
	slices.Reverse(allMemDeltas)
	for place, memDelta := range allMemDeltas {
		memIndexes := memRanks[memDelta]
		tied := len(memIndexes) > 1
		for _, idx := range memIndexes {
			span := t.spans[idx]
			span.memRank = rank{
				place: place + 1,
				tie:   tied,
			}
			t.spans[idx] = span
		}
	}
}

func New() *Trace {
	t := &Trace{
		spans: []span{},
	}
	t.Start(lifetimeSpanName)
	return t
}

func deltaFromVals(a, b uint64) delta {
	if a > b {
		return delta{v: a - b, sign: 1}
	}
	return delta{v: b - a, sign: -1}
}

func humanBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}
