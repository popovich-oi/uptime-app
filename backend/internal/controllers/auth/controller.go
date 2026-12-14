package authcontroller

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"uptime-app/backend/internal/auth"
	"uptime-app/backend/internal/config"
	"uptime-app/backend/internal/httpapi"
	"uptime-app/backend/internal/models"
	"uptime-app/backend/internal/storage"
)

type Controller struct {
	auth *auth.Service
	cfg  config.Config
}

type credentials struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	User        any    `json:"user"`
}

type profileInput struct {
	Username string `json:"username"`
}

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func NewController(service *auth.Service, cfg config.Config) *Controller {
	return &Controller{auth: service, cfg: cfg}
}

func (c *Controller) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth/register", c.register)
	mux.HandleFunc("POST /auth/login", c.login)
	mux.HandleFunc("POST /auth/refresh", c.refresh)
	mux.HandleFunc("POST /auth/logout", c.logout)
	mux.HandleFunc("GET /auth/profile", c.profile)
	mux.HandleFunc("PATCH /auth/profile", c.updateProfile)
	mux.HandleFunc("POST /auth/avatar", c.uploadAvatar)
	mux.HandleFunc("POST /auth/files", c.uploadFile)
	mux.HandleFunc("GET /files/{name}", c.downloadFile)
	mux.HandleFunc("GET /avatars/", c.downloadAvatar)
}

// downloadAvatar serves a previously uploaded avatar.
// @Summary Download an avatar
// @Tags files
// @Produce image/jpeg,image/png
// @Param name path string true "Avatar identifier"
// @Success 200 {file} binary
// @Failure 404
// @Router /avatars/{name} [get]
func (c *Controller) downloadAvatar(w http.ResponseWriter, r *http.Request) {
	http.StripPrefix("/avatars/", http.FileServer(http.Dir(c.cfg.AvatarDir))).ServeHTTP(w, r)
}

// register creates a user and returns access and refresh tokens.
// @Summary Register a user
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body credentials true "Registration credentials"
// @Success 200 {object} tokenResponse
// @Failure 400 {object} map[string]string
// @Failure 413 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /auth/register [post]
func (c *Controller) register(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !decode(w, r, &input) {
		return
	}
	if !valid(input, true) {
		httpapi.WriteError(w, http.StatusBadRequest, "username, valid email and password of at least 8 characters are required")
		return
	}
	user, refresh, err := c.auth.Register(input.Username, input.Email, input.Password)
	if err != nil {
		httpapi.WriteError(w, http.StatusConflict, "username or email already exists")
		return
	}
	c.respond(w, user, refresh)
}

// login authenticates a user and returns access and refresh tokens.
// @Summary Log in
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body credentials true "Login credentials"
// @Success 200 {object} tokenResponse
// @Failure 400 {object} map[string]string
// @Failure 413 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auth/login [post]
func (c *Controller) login(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !decode(w, r, &input) {
		return
	}
	if input.Email == "" || input.Password == "" {
		httpapi.WriteError(w, http.StatusBadRequest, "email and password are required")
		return
	}
	user, refresh, err := c.auth.Login(input.Email, input.Password)
	if err != nil {
		httpapi.WriteError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	c.respond(w, user, refresh)
}

// refresh rotates the refresh cookie and returns a new access token.
// @Summary Refresh access token
// @Tags auth
// @Produce json
// @Success 200 {object} tokenResponse
// @Failure 401 {object} map[string]string
// @Router /auth/refresh [post]
func (c *Controller) refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(c.cfg.RefreshCookieName)
	if err != nil {
		httpapi.WriteError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	user, refresh, err := c.auth.RotateRefresh(cookie.Value)
	if err != nil {
		httpapi.WriteError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	c.respond(w, user, refresh)
}

// logout revokes the refresh cookie and clears it.
// @Summary Log out
// @Tags auth
// @Success 204 {string} string "No Content"
// @Failure 500 {object} map[string]string
// @Router /auth/logout [post]
func (c *Controller) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(c.cfg.RefreshCookieName); err == nil {
		if err := c.auth.RevokeRefresh(cookie.Value); err != nil && !errors.Is(err, auth.ErrInvalidRefreshToken) {
			httpapi.WriteError(w, http.StatusInternalServerError, "could not revoke session")
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: c.cfg.RefreshCookieName, Value: "", Path: "/", HttpOnly: true,
		Secure: c.cfg.CookieSecure, SameSite: parseSameSite(c.cfg.CookieSameSite), MaxAge: -1,
	})
	w.WriteHeader(http.StatusNoContent)
}

// profile returns the authenticated user's profile.
// @Summary Get profile
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Router /auth/profile [get]
func (c *Controller) profile(w http.ResponseWriter, r *http.Request) {
	user, ok := httpapi.CurrentUser(c.auth, w, r)
	if !ok {
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]interface{}{"user": user})
}

// updateProfile changes the authenticated user's username.
// @Summary Update profile
// @Tags auth
// @Accept json
// @Produce json
// @Param profile body profileInput true "Profile changes"
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 413 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /auth/profile [patch]
func (c *Controller) updateProfile(w http.ResponseWriter, r *http.Request) {
	current, ok := httpapi.CurrentUser(c.auth, w, r)
	if !ok {
		return
	}
	var input profileInput
	if !decode(w, r, &input) {
		return
	}
	if len([]rune(input.Username)) < 3 || len([]rune(input.Username)) > 32 {
		httpapi.WriteError(w, http.StatusBadRequest, "username must be between 3 and 32 characters")
		return
	}
	user, err := c.auth.UpdateUsername(current.ID, input.Username)
	if err != nil {
		httpapi.WriteError(w, http.StatusConflict, "username already exists")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]interface{}{"user": user})
}

// uploadAvatar validates and stores a JPEG or PNG avatar.
// @Summary Upload avatar
// @Tags auth
// @Accept mpfd
// @Produce json
// @Param avatar formData file true "JPEG or PNG image (up to 5 MB)"
// @Param username formData string true "Username"
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auth/avatar [post]
func (c *Controller) uploadAvatar(w http.ResponseWriter, r *http.Request) {
	current, ok := httpapi.CurrentUser(c.auth, w, r)
	if !ok {
		return
	}
	name, err := saveAvatar(c.cfg.AvatarDir, r)
	if err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "Выберите корректное изображение JPEG или PNG размером до 5 МБ")
		return
	}
	username := r.FormValue("username")
	user, err := c.auth.UpdateProfile(current.ID, username, "/avatars/"+name)
	if err != nil {
		_ = os.Remove(filepath.Join(c.cfg.AvatarDir, name))
		httpapi.WriteError(w, http.StatusBadRequest, "Не удалось сохранить профиль. Проверьте имя пользователя")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]interface{}{"user": user})
}

// uploadFile accepts any file without trusting its name or declared content type.
// @Summary Upload a file
// @Tags auth
// @Accept mpfd
// @Produce json
// @Param file formData file true "File (up to 25 MB)"
// @Security BearerAuth
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 413 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/files [post]
func (c *Controller) uploadFile(w http.ResponseWriter, r *http.Request) {
	if _, ok := httpapi.CurrentUser(c.auth, w, r); !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 26<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid file or file exceeds 25 MB")
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, _, err := r.FormFile("file")
	if err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()
	name, err := storage.Save(c.cfg.FileDir, file, 25<<20)
	if errors.Is(err, storage.ErrTooLarge) {
		httpapi.WriteError(w, http.StatusRequestEntityTooLarge, "file exceeds 25 MB")
		return
	}
	if err != nil {
		httpapi.WriteError(w, http.StatusInternalServerError, "could not save file")
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, map[string]string{"url": "/files/" + name})
}

// downloadFile streams a previously uploaded file.
// @Summary Download a file
// @Tags files
// @Produce application/octet-stream
// @Param name path string true "File identifier"
// @Success 200 {file} binary
// @Failure 404
// @Router /files/{name} [get]
func (c *Controller) downloadFile(w http.ResponseWriter, r *http.Request) {
	path, ok := storage.Path(c.cfg.FileDir, r.PathValue("name"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "download", info.ModTime(), file)
}

func (c *Controller) respond(w http.ResponseWriter, user *models.User, refresh string) {
	access, err := c.auth.AccessToken(user)
	if err != nil {
		httpapi.WriteError(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: c.cfg.RefreshCookieName, Value: refresh, Path: "/", HttpOnly: true, Secure: c.cfg.CookieSecure, SameSite: parseSameSite(c.cfg.CookieSameSite), Expires: time.Now().Add(c.cfg.RefreshTTL)})
	httpapi.WriteJSON(w, http.StatusOK, tokenResponse{AccessToken: access, User: user})
}

func decode(w http.ResponseWriter, r *http.Request, value any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(value)
	if err == nil {
		var extra any
		if next := decoder.Decode(&extra); next != io.EOF {
			if next == nil {
				err = errors.New("multiple JSON values")
			} else {
				err = next
			}
		}
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpapi.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return false
		}
		httpapi.WriteError(w, http.StatusBadRequest, "invalid JSON")
		return false
	}
	return true
}

func valid(value credentials, registration bool) bool {
	if registration && (len([]rune(value.Username)) < 3 || len([]rune(value.Username)) > 32) {
		return false
	}
	return value.Email != "" && emailPattern.MatchString(value.Email) && value.Password != "" && (!registration || len([]rune(value.Password)) >= 8)
}

func parseSameSite(value string) http.SameSite {
	switch value {
	case "Strict":
		return http.SameSiteStrictMode
	case "None":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}
