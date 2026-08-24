package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"farmctl/internal/audit"
	"farmctl/internal/climate"
	"farmctl/internal/clock"
	"farmctl/internal/console"
	"farmctl/internal/device"
	"farmctl/internal/fertigation"
	"farmctl/internal/greenhouse"
	"farmctl/internal/harvest"
	"farmctl/internal/irrigation"
	"farmctl/internal/ns"
	"farmctl/internal/quota"
	"farmctl/internal/report"
	"farmctl/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dataDir := flag.String("data", "data", "data directory")
	seed := flag.Bool("seed", false, "seed demo data when the store is empty")
	flag.Parse()

	root := store.NewRoot(*dataDir)
	clk := clock.SystemClock{}
	quotas := quota.New(root, clk)
	audits := audit.New(root, clk)
	houses, err := greenhouse.New(root, clk)
	if err != nil {
		log.Fatalf("greenhouse service: %v", err)
	}
	climateSvc := climate.New(root, clk, quotas, audits)
	devices := device.New(root, clk)
	irrigationSvc := irrigation.New(root, clk, climateSvc, devices)
	fertigationSvc := fertigation.New(root, clk)
	harvestSvc := harvest.New(root, clk)
	namespaces := ns.New(root, clk)
	reportSvc := report.New(root, clk, climateSvc)
	server := console.New(root, clk, namespaces, houses, climateSvc, irrigationSvc, fertigationSvc, harvestSvc, quotas, audits, devices, reportSvc)

	if *seed {
		empty, err := storeEmpty(root)
		if err != nil {
			log.Fatalf("inspect data dir: %v", err)
		}
		if empty {
			if err := server.SeedDemo(); err != nil {
				log.Fatalf("seed demo data: %v", err)
			}
			log.Printf("seeded demo data into %s", *dataDir)
		}
	}

	handler := server.NewRouter()
	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("farmctl listening on %s (data=%s)", *addr, *dataDir)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func storeEmpty(root *store.Root) (bool, error) {
	entries, err := os.ReadDir(root.Base())
	if err != nil {
		if os.IsNotExist(err) {
			return true, nil
		}
		return false, err
	}
	return len(entries) == 0, nil
}
