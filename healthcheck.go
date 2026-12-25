package main

import (
	"fmt"
	"net/http"
	"time"

	"goblues-pool/config"
)

// runHealthcheck is used as the container HEALTHCHECK: the final image has
// no shell nor curl, so the binary checks itself. Returns the exit code.
func runHealthcheck(getenv func(string) string) int {
	env, err := config.LoadEnv(getenv)
	if err != nil {
		fmt.Println("healthcheck:", err)
		return 1
	}

	client := &http.Client{Timeout: 3 * time.Second}
	if err := checkHealth(client, "http://127.0.0.1:"+env.Port+"/api/v1/health"); err != nil {
		fmt.Println("healthcheck:", err)
		return 1
	}
	return 0
}

// checkHealth returns nil when url answers 200 OK.
func checkHealth(client *http.Client, url string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return nil
}
