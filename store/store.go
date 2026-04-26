package store

import (
	"database/sql"
	"pulseapi/model"
)

func AddTarget(db *sql.DB, target model.Target) (model.Target, error) {
	err := db.QueryRow("INSERT INTO targets (url, name) VALUES ($1, $2) RETURNING id, created_at", target.URL, target.Name).Scan(&target.ID, &target.CreatedAt)

	if err != nil {
		return model.Target{}, err
	}
	return target, nil
}

func GetAllTargets(db *sql.DB) ([]model.Target, error) {
	targets := []model.Target{}
	rows, err := db.Query("SELECT id, url, name, created_at FROM targets")
	if err != nil {
		return targets, err
	}
	defer rows.Close()
	for rows.Next() {
		var target model.Target
		if err := rows.Scan(&target.ID, &target.URL, &target.Name, &target.CreatedAt); err != nil {
			return targets, err
		}
		targets = append(targets, target)
	}
	return targets, nil
}

func SaveCheckResult(db *sql.DB, checkResult model.CheckResult) error {
	_, err := db.Exec(
		"INSERT INTO check_results (target_id, status, response_time_ms) VALUES ($1, $2, $3)",
		checkResult.TargetID, checkResult.Status, checkResult.ResponseTimeMs,
	)
	return err
}

func GetHistory(db *sql.DB, targetID int) ([]model.CheckResult, error) {
	history, err := db.Query("SELECT id, target_id, status, response_time_ms, checked_at FROM check_results WHERE target_id = $1 ORDER BY checked_at DESC LIMIT 20", targetID)

	if err != nil {
		return nil, err
	}
	defer history.Close()
	results := []model.CheckResult{}
	for history.Next() {
		var val model.CheckResult
		if err := history.Scan(&val.ID, &val.TargetID, &val.Status, &val.ResponseTimeMs, &val.CheckedAt); err != nil {
			return nil, err
		}
		results = append(results, val)
	}
	return results, nil
}
