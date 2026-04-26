package checker

import (
	"database/sql"
	"log"
	"net/http"
	"pulseapi/model"
	"pulseapi/store"
	"time"
)

func Start(db *sql.DB) {
	ticker := time.NewTicker(30 * time.Second)

	for {
		<-ticker.C
		targets, err := store.GetAllTargets(db)

		if err != nil {
			log.Println("Error getting targets: ", err)
		}
		for _, target := range targets {
			start := time.Now()
			resp, err := http.Get(target.URL)
			duration := time.Since(start).Milliseconds()

			result := model.CheckResult{
				TargetID:       target.ID,
				ResponseTimeMs: duration,
			}

			if err != nil {
				result.Status = "down"
			} else {
				result.Status = "up"
				resp.Body.Close()
			}

			if err := store.SaveCheckResult(db, result); err != nil {
				log.Println("Error saving result", err)
			}
			log.Printf("Checked %s — %s (%dms)\n", target.URL, result.Status, result.ResponseTimeMs)
		}
	}
}
