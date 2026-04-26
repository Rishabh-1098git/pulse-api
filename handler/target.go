package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"pulseapi/model"
	"pulseapi/store"
	"strconv"
	"strings"
)

type TargetHandler struct {
	db *sql.DB
}

func NewTargetHandler(db *sql.DB) *TargetHandler {
	return &TargetHandler{db: db}
}

func (h *TargetHandler) AddTarget(w http.ResponseWriter, r *http.Request) {
	var target model.Target
	err := json.NewDecoder(r.Body).Decode(&target)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	target, err = store.AddTarget(h.db, target)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(target)
}

func (h *TargetHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	val, err := store.GetAllTargets(h.db)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(val)
}

//	Sahi — URL: /targets/42/history
//
// parts = ["", "targets", "42", "history"]
func (h *TargetHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	id, err := strconv.Atoi(parts[2])

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	history, err := store.GetHistory(h.db, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(history)
}
