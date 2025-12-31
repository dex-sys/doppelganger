package engine

import (
	"fmt"
	"time"

	"doppelganger/config"
	"doppelganger/internal/requester"
	"doppelganger/internal/utils"
)

// PerformWarmUp sends a small burst of requests to prepare the target.
func PerformWarmUp(cfg *config.Config) {
	utils.Debug(cfg.Verbose, "Starting warm-up phase...")

	// Warm-up parameters
	count := 5
	success := 0

	for i := 0; i < count; i++ {
		client := requester.MakeClient(cfg)
		// Use a short timeout for warmup
		// Modifying cfg.Timeout globally is bad, but for warmup we want speed.
		// Since we reuse requester code which uses cfg.Timeout, we might just accept it.

		// Note: We should probably apply templates here too to simulate real traffic?
		// Yes, because servers might cache identical requests or block repeaters.

		// Apply template
		localCfg := *cfg
		localCfg.Payload = requester.ApplyTemplate(cfg.Payload)
		localCfg.URL = requester.ApplyTemplate(cfg.URL)

		start := time.Now()
		resp, _, _, err := requester.SendRequest(client, &localCfg)

		if err == nil {
			resp.Body.Close()
			success++
			utils.Debug(cfg.Verbose, "Warm-up request %d/%d: %d OK (%v)", i+1, count, resp.StatusCode, time.Since(start))
		} else {
			utils.Debug(cfg.Verbose, "Warm-up request %d/%d: Failed (%v)", i+1, count, err)
		}

		// Slight delay
		time.Sleep(50 * time.Millisecond)
	}

	if success == 0 {
		fmt.Println("WARNING: All warm-up requests failed. The attack may fail.")
	} else {
		utils.Debug(cfg.Verbose, "Warm-up complete. %d/%d succeeded.", success, count)
	}
}
