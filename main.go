// Experiment 001 uses integer search to measure the work saved by sharing
// discoveries. Workers follow a fixed rule, so the experiment measures
// coordination without introducing model inference or judging reasoning quality.
package main

import (
	"encoding/json"
	"flag"
	"math"
	"math/rand"
	"os"
	"runtime"
	"time"
)

func main() {
	n := flag.Int("workers", 4, "workers per search (1-64)")
	seed := flag.Int64("seed", 42, "first input seed")
	pairs := flag.Int("pairs", 1, "number of seeds, each with and without a zero")
	delay := flag.Duration("delay", time.Millisecond, "pause between rounds")
	loss := flag.Float64("loss", 0, "fraction of UDP sends to discard before transmission")
	cadence := flag.Int("cadence", 0, "experiment 002 repetition (1-3), with fixed settings")
	transport := flag.Int("transport", 0, "experiment 003 repetition (1-3), fixed settings")
	decisionsDir := flag.String("decisions", "", "experiment 004 output directory (fixed design)")
	selectiveDir := flag.String("selective", "", "experiment 005 output directory (fixed design)")
	flag.Parse()
	if *selectiveDir != "" {
		if flag.NFlag() != 1 || flag.NArg() != 0 {
			flag.Usage()
			os.Exit(2)
		}
		runSelective(*selectiveDir)
		return
	}
	if *decisionsDir != "" {
		if flag.NFlag() != 1 || flag.NArg() != 0 {
			flag.Usage()
			os.Exit(2)
		}
		runDecisions(*decisionsDir)
		return
	}
	if *transport != 0 {
		if *transport < 1 || *transport > 3 || flag.NFlag() != 1 || flag.NArg() != 0 {
			flag.Usage()
			os.Exit(2)
		}
		runTransport(*transport)
		return
	}
	if *cadence != 0 {
		if *cadence < 1 || *cadence > 3 || flag.NFlag() != 1 || flag.NArg() != 0 {
			flag.Usage()
			os.Exit(2)
		}
		runCadence(*cadence)
		return
	}
	if *n < 1 || *n > 64 || *pairs < 1 || *delay < 0 || math.IsNaN(*loss) || *loss < 0 || *loss > 1 || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	enc := json.NewEncoder(os.Stdout)
	order := rand.New(rand.NewSource(*seed))
	for i := range *pairs {
		s := *seed + int64(i)
		for _, zero := range []bool{false, true} {
			jobs := workload(s, *n, zero)
			expected := oracle(jobs)
			// All four policies receive the same blocks and exhaustive answer check.
			// The none control withholds broadcasts but retains result collection.
			modes := []string{"none", "fifo", "latest", "udp"}
			order.Shuffle(len(modes), func(i, j int) { modes[i], modes[j] = modes[j], modes[i] })
			for _, mode := range modes {
				r := run(jobs, mode, s, *delay, *loss)
				check(enc.Encode(struct {
					Result
					Expected     int
					Zero         bool
					Workers      int
					DelayNS      int64
					UDPLoss      float64
					Go, OS, Arch string
					GOMAXPROCS   int
				}{r, expected, zero, *n, delay.Nanoseconds(), *loss, runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.GOMAXPROCS(0)}))
				if r.Answer != expected {
					os.Exit(1)
				}
			}
		}
	}
}

// Experiment 002 fixes workload and transport, then randomizes the order
// of all twelve combinations independently for each input.
func runCadence(rep int) {
	order := rand.New(rand.NewSource(int64(2002 + rep)))
	enc := json.NewEncoder(os.Stdout)
	for seed := int64(1001); seed <= 1024; seed++ {
		jobs := workload(seed, 4, false)
		expected := oracle(jobs)
		type condition struct {
			mode  string
			every int
		}
		var plan []condition
		for _, k := range []int{1, 2, 3, 5, 10, 20} {
			for _, mode := range []string{"fifo", "latest"} {
				plan = append(plan, condition{mode, k})
			}
		}
		order.Shuffle(len(plan), func(i, j int) { plan[i], plan[j] = plan[j], plan[i] })
		for _, c := range plan {
			r := runEvery(jobs, c.mode, seed, time.Millisecond, 0, c.every)
			check(enc.Encode(struct {
				Result
				Rep, Every, Expected, Workers, DelayNS, GOMAXPROCS int
				Zero                                               bool
				UDPLoss                                            float64
			}{r, rep, c.every, expected, 4, 1000000, runtime.GOMAXPROCS(0), false, 0}))
			if r.Answer != expected || r.Generated != r.Replaced+r.Pending+r.Sent || r.Received > r.Sent || r.Applied > r.Received || c.every == 1 && r.Replaced != 0 {
				os.Exit(1)
			}
		}
	}
}
