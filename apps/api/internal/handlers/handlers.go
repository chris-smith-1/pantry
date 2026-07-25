package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/chris-smith-1/pantry/apps/api/internal/models"
)

type Handler struct {
	db *sql.DB
}

func New(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) ListMeals(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT id, name, created_at, updated_at
		FROM meals
		ORDER BY name ASC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load meals")
		return
	}
	defer rows.Close()

	meals := make([]models.Meal, 0)
	for rows.Next() {
		var meal models.Meal
		if err := rows.Scan(&meal.ID, &meal.Name, &meal.CreatedAt, &meal.UpdatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to read meals")
			return
		}
		meals = append(meals, meal)
	}

	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load meals")
		return
	}

	writeJSON(w, http.StatusOK, meals)
}

func (h *Handler) CreateMeal(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	result, err := h.db.ExecContext(r.Context(), `
		INSERT INTO meals (name) VALUES (?)
	`, name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create meal")
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create meal")
		return
	}

	meal := models.Meal{
		ID:        id,
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	writeJSON(w, http.StatusCreated, meal)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func IsNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
