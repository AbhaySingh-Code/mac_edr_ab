package main

import (
	"fmt"
	"net/http"
	"time"
)

// 1. The worker: Each worker acts like an independent browser tab
// It pulls a URL from the 'urls' channel, fetches it, and pushes the result to 'results'
func siteChecker(id int, urls chan string, results chan string) {
	for url := range urls {
		//set a quick timeout so we don't hang forever
		client := http.Client{Timeout: 3 * time.Second}

		startTime := time.Now()
		resp, err := client.Get(url)
		duration := time.Since(startTime)

		if err != nil {
			//IF the site is down or timed out, send the error back
			results <- fmt.Sprintf("[Worker %d] %s failed after %v", id, url, duration)
		} else {
			//If the site responded, send the status code back
			//results <- fmt.Sprintf("[Worker %d] %s returned status %d in %v", id, url, resp, duration)

			// INSTEAD OF: results <- fmt.Sprintf("... returned status %d", resp)
			// DO THIS:
			results <- fmt.Sprintf("[Worker %d] %s returned status %d in %v", id, url, resp.StatusCode, duration)

			resp.Body.Close()
		}
	}
}

func main() {
	//Targets to check
	targetSites := []string{
		"https://google.com",
		"https://github.com",
		"https://kali.org",
		"https://httpbin.org/delay/2",
		"http://go.dev",
	}

	//2. Setup our pipelines
	urlsPipeline := make(chan string, 5)
	resultsPipeline := make(chan string, 5)

	//3. Start 3 background workers
	// These 3 workers start immediately waiting for urls to appear
	for w := 1; w <= 3; w++ {
		go siteChecker(w, urlsPipeline, resultsPipeline)
	}

	//4. Feed the urls into the pipeline
	for _, url := range targetSites {
		urlsPipeline <- url
	}

	//5. Close the channel
	close(urlsPipeline)

	//6. Collect the results
	for i := 1; i <= 5; i++ {
		outcome := <-resultsPipeline
		fmt.Println(outcome)
	}
}

