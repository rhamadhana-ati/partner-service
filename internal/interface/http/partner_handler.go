package http

import (
	"net/http"

	"partner-service/internal/domain/entity"
	"partner-service/internal/usecase"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type PartnerHandler struct {
	usecase usecase.PartnerUsecase
}

func NewPartnerHandler(usecase usecase.PartnerUsecase) *PartnerHandler {
	return &PartnerHandler{
		usecase: usecase,
	}
}

type createPartnerRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// Create godoc
// @Summary Create a new partner
// @Description Create a new partner with name, email, and phone
// @Tags partners
// @Accept json
// @Produce json
// @Param partner body createPartnerRequest true "Partner Request"
// @Success 201 {object} entity.Partner
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /partners [post]
func (h *PartnerHandler) Create(c echo.Context) error {
	var req createPartnerRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	partner, err := h.usecase.CreatePartner(c.Request().Context(), req.Name, req.Email, req.Phone)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, partner)
}

// Get godoc
// @Summary Get a partner
// @Description Get a partner by ID
// @Tags partners
// @Accept json
// @Produce json
// @Param id path string true "Partner ID"
// @Success 200 {object} entity.Partner
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /partners/{id} [get]
func (h *PartnerHandler) Get(c echo.Context) error {
	id := c.Param("id")

	// Authorization Check
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	role := claims["role"].(string)
	userCompanyID := claims["companyId"].(string)

	if role == "partner" && userCompanyID != id {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden accessing other partner data"})
	}

	partner, err := h.usecase.GetPartner(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if partner == nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "partner not found"})
	}
	return c.JSON(http.StatusOK, partner)
}

// List godoc
// @Summary List partners
// @Description Get all partners
// @Tags partners
// @Accept json
// @Produce json
// @Success 200 {array} entity.Partner
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /partners [get]
func (h *PartnerHandler) List(c echo.Context) error {
	partners, err := h.usecase.ListPartners(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, partners)
}

type updatePartnerRequest struct {
	Name   string               `json:"name"`
	Email  string               `json:"email"`
	Phone  string               `json:"phone"`
	Status entity.PartnerStatus `json:"status"`
}

// Update godoc
// @Summary Update a partner
// @Description Update a partner by ID
// @Tags partners
// @Accept json
// @Produce json
// @Param id path string true "Partner ID"
// @Param partner body updatePartnerRequest true "Partner Update Request"
// @Success 200 {object} entity.Partner
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /partners/{id} [put]
func (h *PartnerHandler) Update(c echo.Context) error {
	id := c.Param("id")

	// Authorization Check
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	role := claims["role"].(string)
	userCompanyID := claims["companyId"].(string)

	if role == "partner" && userCompanyID != id {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden accessing other partner data"})
	}

	var req updatePartnerRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	partner, err := h.usecase.UpdatePartner(c.Request().Context(), id, req.Name, req.Email, req.Phone, req.Status)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, partner)
}

// Delete godoc
// @Summary Delete a partner
// @Description Delete a partner by ID
// @Tags partners
// @Accept json
// @Produce json
// @Param id path string true "Partner ID"
// @Success 204 {object} nil
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /partners/{id} [delete]
func (h *PartnerHandler) Delete(c echo.Context) error {
	id := c.Param("id")

	// Authorization Check
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	role := claims["role"].(string)
	userCompanyID := claims["companyId"].(string)

	if role == "partner" && userCompanyID != id {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden accessing other partner data"})
	}

	if err := h.usecase.DeletePartner(c.Request().Context(), id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *PartnerHandler) RegisterRoutes(e *echo.Group) {
	g := e.Group("/partners")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}
