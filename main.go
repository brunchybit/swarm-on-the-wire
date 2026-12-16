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
	flag.Parse()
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
			modes := []string{"fifo", "latest", "udp"}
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
