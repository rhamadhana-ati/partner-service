package http

import (
	"net/http"
	"time"

	"partner-service/internal/infrastructure/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	cfg *config.Config
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		cfg: cfg,
	}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

type jwtCustomClaims struct {
	Username  string `json:"username"`
	Role      string `json:"role"`
	CompanyID string `json:"companyId"`
	jwt.RegisteredClaims
}

// Login godoc
// @Summary Login to get bearer token
// @Description Login with username and password default user : atiuser password : ati1234. For test partner use user: test / password: test
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body loginRequest true "Login Credentials"
// @Success 200 {object} loginResponse
// @Failure 401 {object} map[string]string
// @Router /login [post]
func (h *AuthHandler) Login(c echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	var role, companyID string

	// Check for Admin
	if req.Username == h.cfg.AuthUser && req.Password == h.cfg.AuthPassword {
		role = "admin"
		companyID = "" // Admin has no specific company, or access to all
	} else if req.Username == "test" && req.Password == "test" {
		// Hardcoded Test Partner
		role = "partner"
		companyID = "test"
	} else {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
	}

	// Set custom claims
	claims := &jwtCustomClaims{
		Username:  req.Username,
		Role:      role,
		CompanyID: companyID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 72)),
		},
	}

	// Create token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Generate encoded token and send it as response
	t, err := token.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not generate token"})
	}

	return c.JSON(http.StatusOK, loginResponse{Token: t})
}
