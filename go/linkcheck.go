package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
)

func isZapplyHost(host string) bool {
	return strings.Contains(strings.ToLower(host), "zapply.jobs")
}

func isClosedZapplyBoard(u *url.URL) bool {
	if !isZapplyHost(u.Host) {
		return false
	}
	path := strings.Trim(strings.ToLower(u.Path), "/")
	return path == "jobs"
}

func checkLink(urlStr string) (bool, string) {
	if !isZapplyHost(urlStr) {
		return true, "live"
	}

	out, err := exec.Command("curl", "-s", "-L", "-m", "8", "--max-redirs", "4", "-o", os.DevNull, "-w", "%{http_code} %{url_effective}", urlStr).Output()
	if err != nil {
		return true, "err"
	}

	parts := strings.SplitN(strings.TrimSpace(string(out)), " ", 2)
	if len(parts) < 2 {
		return true, "err"
	}

	code, eff := parts[0], parts[1]
	parsed, err := url.Parse(eff)
	if err != nil {
		return true, "err"
	}

	if isClosedZapplyBoard(parsed) {
		fmt.Printf("removed: %s -> %s\n", urlStr, eff)
		return false, "closed"
	}

	if code == "403" && isZapplyHost(parsed.Host) {
		return true, "blocked"
	}

	return true, "live"
}

func keepLiveJobs(jobs []JobListing) []JobListing {
	alive := make([]JobListing, 0, len(jobs))
	var zapply []JobListing
	for _, job := range jobs {
		if !isZapplyHost(job.Link) {
			alive = append(alive, job)
			continue
		}
		zapply = append(zapply, job)
	}

	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		live    atomic.Int64
		closed  atomic.Int64
		blocked atomic.Int64
	)
	workers := make(chan struct{}, 8)

	for _, job := range zapply {
		wg.Add(1)
		go func(job JobListing) {
			defer wg.Done()

			workers <- struct{}{}
			keep, status := checkLink(job.Link)
			<-workers

			switch status {
			case "closed":
				closed.Add(1)
			case "blocked":
				blocked.Add(1)
			default:
				live.Add(1)
			}

			if !keep {
				return
			}

			mu.Lock()
			alive = append(alive, job)
			mu.Unlock()
		}(job)
	}

	wg.Wait()
	fmt.Printf("zapply check: %d total, %d live, %d closed, %d blocked (403)\n", len(zapply), live.Load(), closed.Load(), blocked.Load())
	return alive
}
