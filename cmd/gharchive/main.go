package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/go-monk/gharchive"
)

var usage = func() {
	fmt.Fprintf(flag.CommandLine.Output(), "download archives of GitHub events from https://gharchive.org\n")
	flag.PrintDefaults()
}

func main() {
	flag.Usage = usage
	dir := flag.String("dir", "archives", "directory for downloaded archives")
	conc := flag.Int("conc", 5, "maximum number of concurrent downloads")
	start := gharchive.Timestamp{Time: time.Now().Add(-24 * time.Hour)}
	flag.Var(&start, "start", "oldest archive time in YYYY-MM-DD-HH format")
	stop := gharchive.Timestamp{Time: time.Now()}
	flag.Var(&stop, "stop", "newest archive time in YYYY-MM-DD-HH format")
	flag.Parse()

	if err := os.MkdirAll(*dir, 0o750); err != nil {
		log.Fatal(err)
	}

	timestamps := gharchive.TimestampsBetween(start.Time, stop.Time)

	// For limiting concurrency.
	semaphore := make(chan struct{}, *conc)
	var wg sync.WaitGroup

	for _, ts := range timestamps {
		wg.Go(func() {
			semaphore <- struct{}{}        // acquire token
			defer func() { <-semaphore }() // release token

			if err := gharchive.Download(*dir, ts); err != nil {
				log.Print(err)
			}
		})
	}

	wg.Wait()
}
