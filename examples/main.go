package main

import (
	"time"

	"github.com/jaypipes/gtrace"
)

var (
	trace = gtrace.New()
)

func createMatrix() map[int][]int {
	trace.Start("createMatrix")
	defer trace.End("createMatrix")

	nrows := 100 * 1000
	ncols := 10
	rows := make(map[int][]int, nrows)
	for x := range nrows {
		row := make([]int, ncols)
		for y := range ncols {
			row[y] = y + x
		}
		rows[x] = row
	}
	return rows
}

func sleep() {
	trace.Start("sleep")
	defer trace.End("sleep")

	time.Sleep(2 * time.Second)
}

func main() {
	_ = createMatrix()
	sleep()
	trace.PrintSummary()
}
