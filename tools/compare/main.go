// What golang.org/x/time/rate answers to random questions, one line each, for
// tests/go_test.bx:
//
//	cd tools/compare && go run . [seed] > ../../tests/data/go.txt
//
// Times are in milliseconds, waits in microseconds.
//
//	new interval burst      a limiter, one token each interval
//	allow at n yes          AllowN
//	wait at n us            ReserveN: how long to wait, -1 for never
//	cancel at               CancelAt, of the last one, while it waits
//	rate at interval        SetLimitAt
//	left at n               TokensAt, whole ones
package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	seed := int64(1)
	if len(os.Args) > 1 {
		seed, _ = strconv.ParseInt(os.Args[1], 10, 64)
	}
	r := rand.New(rand.NewSource(seed))
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	intervals := []int{1, 5, 40, 250, 1000}
	start := time.Unix(1_800_000_000, 0)

	for c := 0; c < 200; c++ {
		every := intervals[r.Intn(len(intervals))]
		burst := 1 + r.Intn(12)
		l := rate.NewLimiter(rate.Every(time.Duration(every)*time.Millisecond), burst)
		fmt.Fprintln(out, "new", every, burst)
		at := 0
		for q := 0; q < 40; q++ {
			at += r.Intn(3) * r.Intn(2*every+1)
			now := start.Add(time.Duration(at) * time.Millisecond)
			n := 1 + r.Intn(4)
			switch k := r.Intn(10); {
			case k < 5:
				fmt.Fprintln(out, "allow", at, n, l.AllowN(now, n))
			case k < 8:
				res := l.ReserveN(now, n)
				us := int64(-1)
				if res.OK() {
					us = int64(math.Round(float64(res.DelayFrom(now)) / 1000))
				}
				fmt.Fprintln(out, "wait", at, n, us)
				if us > 0 && r.Intn(2) == 0 {
					res.CancelAt(now)
					fmt.Fprintln(out, "cancel", at)
				}
			case k < 9 && l.TokensAt(now) >= 0:
				every = intervals[r.Intn(len(intervals))]
				l.SetLimitAt(now, rate.Every(time.Duration(every)*time.Millisecond))
				fmt.Fprintln(out, "rate", at, every)
			default:
				left := math.Floor(l.TokensAt(now) + 1e-6)
				fmt.Fprintln(out, "left", at, int(math.Max(left, 0)))
			}
		}
	}
}
