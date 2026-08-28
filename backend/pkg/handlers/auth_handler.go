package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/models"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/utils"
)

type AuthHandler struct {
	DB       *sql.DB
	Sessions *auth.SessionManager
}

func NewAuthHandler(db *sql.DB, sessions *auth.SessionManager) *AuthHandler {
	return &AuthHandler{DB: db, Sessions: sessions}
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	DateOfBirth string `json:"date_of_birth"`
	Nickname    string `json:"nickname"`
	AboutMe     string `json:"about_me"`
	IsPublic    *bool  `json:"is_public"`
}
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input registerRequest
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			utils.Error(w, http.StatusBadRequest, "invalid_request", "invalid form data")
			return
		}
		input.Email, input.Password, input.FirstName, input.LastName = r.FormValue("email"), r.FormValue("password"), r.FormValue("first_name"), r.FormValue("last_name")
		input.DateOfBirth, input.Nickname, input.AboutMe = r.FormValue("date_of_birth"), r.FormValue("nickname"), r.FormValue("about_me")
	} else if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)
	input.Nickname = strings.TrimSpace(input.Nickname)
	input.AboutMe = strings.TrimSpace(input.AboutMe)
	if err := utils.Required(input.Email, input.Password, input.FirstName, input.LastName, input.DateOfBirth); err != nil {
		utils.Error(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if !utils.ValidEmail(input.Email) {
		utils.Error(w, http.StatusBadRequest, "validation_error", "invalid email")
		return
	}
	if len(input.Password) < 8 {
		utils.Error(w, http.StatusBadRequest, "validation_error", "password must be at least 8 characters")
		return
	}
	if !utils.ValidDOB(input.DateOfBirth) {
		utils.Error(w, http.StatusBadRequest, "validation_error", "date_of_birth must use YYYY-MM-DD")
		return
	}
	var exists int
	if err := h.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, input.Email).Scan(&exists); err != nil {
		utils.Error(w, http.StatusInternalServerError, "database_error", "failed to check email")
		return
	}
	if exists > 0 {
		utils.Error(w, http.StatusConflict, "email_exists", "email is already registered")
		return
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "password_error", "failed to secure password")
		return
	}
	id, err := newAuthID()
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "id_error", "failed to create user")
		return
	}
	public := 1
	if input.IsPublic != nil && !*input.IsPublic {
		public = 0
	}
	var avatarPath string
	if r.MultipartForm != nil {
		if file := singleUploadedFile(r, "avatar"); file != nil {
			avatarPath, err = utils.SaveUpload(file)
			if err != nil {
				utils.Error(w, http.StatusBadRequest, "invalid_avatar", err.Error())
				return
			}
		}
	}

	_, err = h.DB.Exec(`INSERT INTO users (id,email,password_hash,first_name,last_name,dob,nickname,about_me,avatar_path,is_public) VALUES (?,?,?,?,?,?,?,?,?,?)`, id, input.Email, hash, input.FirstName, input.LastName, input.DateOfBirth, input.Nickname, input.AboutMe, avatarPath, public)
	if err != nil {
		if avatarPath != "" {
			_ = os.Remove(avatarPath)
		}
		utils.Error(w, http.StatusInternalServerError, "database_error", "failed to create user")
		return
	}
	dateOfBirth, _ := time.Parse("2006-01-02", input.DateOfBirth)
	user := models.User{ID: id, Email: input.Email, FirstName: input.FirstName, LastName: input.LastName, DateOfBirth: dateOfBirth, Nickname: input.Nickname, AboutMe: input.AboutMe, AvatarPath: avatarPath, IsPublic: public == 1, IsPrivate: public == 0}
	if err = h.Sessions.Create(strconv.FormatInt(id, 10), w); err != nil {
		utils.Error(w, http.StatusInternalServerError, "session_error", "failed to create session")
		return
	}
	utils.JSON(w, http.StatusCreated, map[string]any{"data": user})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input loginRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	var hash string
	var user models.User
	var public int
	var dateOfBirth string
	err := h.DB.QueryRow(`SELECT id,email,password_hash,first_name,last_name,dob,COALESCE(avatar_path, ''),COALESCE(nickname, ''),COALESCE(about_me, ''),is_public,created_at FROM users WHERE email = ?`, input.Email).Scan(&user.ID, &user.Email, &hash, &user.FirstName, &user.LastName, &dateOfBirth, &user.AvatarPath, &user.Nickname, &user.AboutMe, &public, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		utils.Error(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or password")
		return
	}
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "database_error", "failed to load user")
		return
	}
	if auth.ComparePassword(hash, input.Password) != nil {
		utils.Error(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or password")
		return
	}
	user.DateOfBirth, _ = time.Parse("2006-01-02", dateOfBirth)
	user.IsPublic = public != 0
	user.IsPrivate = !user.IsPublic
	if err = h.Sessions.Create(strconv.FormatInt(user.ID, 10), w); err != nil {
		utils.Error(w, http.StatusInternalServerError, "session_error", "failed to create session")
		return
	}
	utils.JSON(w, http.StatusOK, map[string]any{"data": user})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.Sessions.Destroy(w, r); err != nil {
		utils.Error(w, http.StatusInternalServerError, "session_error", "failed to destroy session")
		return
	}
	utils.JSON(w, http.StatusOK, map[string]bool{"success": true})
}

func newAuthID() (int64, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return 0, err
	}
	id := int64(binary.BigEndian.Uint64(b) & 0x7fffffffffffffff)
	if id == 0 {
		return newAuthID()
	}
	return id, nil
}
