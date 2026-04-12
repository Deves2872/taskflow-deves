package handler

import (
	"encoding/json"
	"net/http"

	"taskflow/internal/service"
	"taskflow/internal/utils"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

// @Summary Register user
// @Tags auth
// @Accept json
// @Produce json
// @Param body body models.RegisterRequest true "Create Account"
// @Success 201 {object} models.RegisterResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	data, err := h.service.Register(r.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "Registration Failed!!!", nil)
		return
	}

	utils.Success(w, http.StatusOK, data, "Success")
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return JWT
// @Tags auth
// @Accept json
// @Produce json
// @Param body body models.LoginRequest true "Login data"
// @Success 200 {object} models.LoginResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	token, err := h.service.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		utils.Error(w, http.StatusUnauthorized, "Invalid Credentials!!!", nil)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // true in prod (HTTPS)
		SameSite: http.SameSiteLaxMode,
	})
	utils.Success(w, http.StatusOK, token, "Success")
}
