package monitorcontroller

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"uptime-app/backend/internal/auth"
	"uptime-app/backend/internal/httpapi"
	"uptime-app/backend/internal/models"
)

type Controller struct {
	auth *auth.Service
	db   *gorm.DB
}
type input struct {
	URL           string `json:"url"`
	IntervalValue int    `json:"interval_value"`
	IntervalUnit  string `json:"interval_unit"`
}
type listResponse struct {
	Monitors []models.Monitor `json:"monitors"`
}
type createResponse struct {
	Monitor models.Monitor `json:"monitor"`
}

func NewController(service *auth.Service, db *gorm.DB) *Controller {
	return &Controller{auth: service, db: db}
}

func (c *Controller) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /monitors", c.list)
	mux.HandleFunc("POST /monitors", c.create)
	mux.HandleFunc("PUT /monitors/{id}", c.update)
	mux.HandleFunc("DELETE /monitors/{id}", c.delete)
}

// update replaces the settings of a monitor owned by the authenticated user.
// @Summary Update a monitor
// @Tags monitors
// @Accept json
// @Produce json
// @Param id path int true "Monitor ID"
// @Param monitor body input true "Monitor settings"
// @Security BearerAuth
// @Success 200 {object} createResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 413 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /monitors/{id} [put]
func (c *Controller) update(w http.ResponseWriter, r *http.Request) {
	user, ok := httpapi.CurrentUser(c.auth, w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid monitor ID")
		return
	}
	var value input
	err = decodeInput(w, r, &value)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		httpapi.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return
	}
	seconds, intervalErr := intervalSeconds(value.IntervalValue, value.IntervalUnit)
	if err != nil || !validURL(value.URL) || intervalErr != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "valid URL and interval are required")
		return
	}
	var monitor models.Monitor
	result := c.db.Model(&monitor).Clauses(clause.Returning{}).Where("id = ? AND user_id = ?", id, user.ID).Updates(map[string]any{
		"url": value.URL, "interval_seconds": seconds,
		"status":          gorm.Expr("CASE WHEN url <> ? THEN ? ELSE status END", value.URL, "pending"),
		"status_code":     gorm.Expr("CASE WHEN url <> ? THEN NULL ELSE status_code END", value.URL),
		"last_checked_at": gorm.Expr("CASE WHEN url <> ? THEN NULL ELSE last_checked_at END", value.URL),
	})
	if result.Error != nil {
		httpapi.WriteError(w, http.StatusInternalServerError, "could not update monitor")
		return
	}
	if result.RowsAffected == 0 {
		httpapi.WriteError(w, http.StatusNotFound, "monitor not found")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, createResponse{Monitor: monitor})
}

// delete removes a monitor owned by the authenticated user.
// @Summary Delete a monitor
// @Tags monitors
// @Produce json
// @Param id path int true "Monitor ID"
// @Security BearerAuth
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /monitors/{id} [delete]
func (c *Controller) delete(w http.ResponseWriter, r *http.Request) {
	user, ok := httpapi.CurrentUser(c.auth, w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid monitor ID")
		return
	}
	result := c.db.Where("id = ? AND user_id = ?", id, user.ID).Delete(&models.Monitor{})
	if result.Error != nil {
		httpapi.WriteError(w, http.StatusInternalServerError, "could not delete monitor")
		return
	}
	if result.RowsAffected == 0 {
		httpapi.WriteError(w, http.StatusNotFound, "monitor not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// list returns monitors owned by the authenticated user.
// @Summary List monitors
// @Tags monitors
// @Produce json
// @Security BearerAuth
// @Success 200 {object} listResponse
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /monitors [get]
func (c *Controller) list(w http.ResponseWriter, r *http.Request) {
	user, ok := httpapi.CurrentUser(c.auth, w, r)
	if !ok {
		return
	}
	var monitors []models.Monitor
	if err := c.db.Where("user_id = ?", user.ID).Order("created_at DESC").Find(&monitors).Error; err != nil {
		httpapi.WriteError(w, http.StatusInternalServerError, "could not load monitors")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]interface{}{"monitors": monitors})
}

// create adds a monitor for the authenticated user.
// @Summary Create a monitor
// @Tags monitors
// @Accept json
// @Produce json
// @Param monitor body input true "Monitor settings"
// @Security BearerAuth
// @Success 201 {object} createResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 413 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /monitors [post]
func (c *Controller) create(w http.ResponseWriter, r *http.Request) {
	user, ok := httpapi.CurrentUser(c.auth, w, r)
	if !ok {
		return
	}
	var value input
	decodeErr := decodeInput(w, r, &value)
	var tooLarge *http.MaxBytesError
	if errors.As(decodeErr, &tooLarge) {
		httpapi.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return
	}
	seconds, intervalErr := intervalSeconds(value.IntervalValue, value.IntervalUnit)
	if decodeErr != nil || !validURL(value.URL) || intervalErr != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "valid URL and interval are required")
		return
	}
	monitor := models.Monitor{UserID: user.ID, URL: value.URL, IntervalSeconds: seconds}
	if err := c.db.Create(&monitor).Error; err != nil {
		httpapi.WriteError(w, http.StatusInternalServerError, "could not create monitor")
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, map[string]interface{}{"monitor": monitor})
}

func decodeInput(w http.ResponseWriter, r *http.Request, value *input) error {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	decoder := json.NewDecoder(r.Body)
	decodeErr := decoder.Decode(value)
	if decodeErr == nil {
		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			if err == nil {
				decodeErr = errors.New("multiple JSON values")
			} else {
				decodeErr = err
			}
		}
	}
	return decodeErr
}

func validURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	return utf8.RuneCountInString(raw) <= 2048 && err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
func intervalSeconds(value int, unit string) (int, error) {
	if value < 1 {
		return 0, fmt.Errorf("interval must be positive")
	}
	multiplier := map[string]int{"seconds": 1, "minutes": 60, "hours": 3600}[unit]
	if multiplier == 0 || value > 9007199254740991/multiplier {
		return 0, fmt.Errorf("invalid interval")
	}
	return value * multiplier, nil
}
