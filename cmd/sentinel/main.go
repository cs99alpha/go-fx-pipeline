// sentinel is a small concurrency demo: a producer feeds a million synthetic
// transactions to a pool of workers, which "convert" them and log the
// very large ones to an audit file through a single writer goroutine.
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

const (
	totalRows    = 1_000_000
	numWorkers   = 8
	auditLimit   = 990_000 // only log the "whales" to keep the audit file small
	usdToInrRate = 82.5    // fixed rate, demo only
)

// Auditor is the contract for anything that wants to observe transactions.
type Auditor interface {
	Audit(id int, amount float64)
}

// ConsoleAuditor prints very large transactions to stdout.
type ConsoleAuditor struct{}

func (ConsoleAuditor) Audit(id int, amount float64) {
	if amount > auditLimit {
		fmt.Printf("[AUDIT] Transaction %d is massive: %.2f\n", id, amount)
	}
}

type Transaction struct {
	ID     int
	Amount float64
}

func main() {
	f, err := os.Create("audit_log.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	writer := bufio.NewWriter(f)
	defer writer.Flush()

	jobs := make(chan Transaction, 100) // small buffer for back-pressure
	audited := make(chan Transaction, 100)
	var workers sync.WaitGroup
	var auditor Auditor = ConsoleAuditor{}

	start := time.Now()

	// A single goroutine owns the writer: bufio.Writer is not safe for
	// concurrent use, so workers send results to it instead of writing.
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for t := range audited {
			fmt.Fprintf(writer, "%d,%.2f,AUDIT_PASSED\n", t.ID, t.Amount)
		}
	}()

	for w := 0; w < numWorkers; w++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for t := range jobs {
				_ = t.Amount * usdToInrRate // the "FX math"
				auditor.Audit(t.ID, t.Amount)
				if t.Amount > auditLimit {
					audited <- t
				}
			}
		}()
	}

	for i := 1; i <= totalRows; i++ {
		jobs <- Transaction{ID: i, Amount: float64(i)}
	}
	close(jobs)
	workers.Wait()
	close(audited)
	<-writerDone

	fmt.Printf("\n--- Report ---\nProcessed: %d rows\nDuration: %v\n", totalRows, time.Since(start))
}
