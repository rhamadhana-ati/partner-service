package http

import (
	"net/http"

	"partner-service/internal/domain/entity"
	"partner-service/internal/usecase"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type MessageTemplateHandler struct {
	mtUsecase usecase.MessageTemplateUsecase
}

func NewMessageTemplateHandler(e *echo.Echo, mtUsecase usecase.MessageTemplateUsecase) *MessageTemplateHandler {
	handler := &MessageTemplateHandler{
		mtUsecase: mtUsecase,
	}

	// Routes
	// Assuming these are nested under partner? Or top level?
	// User said "companyId in message_templates is the 'foreign key' for partners"
	// So it makes sense to have /partners/:id/templates
	// But let's register them in main to keep handler clean, or register here?
	// Partner handler registered them in main? No, it seemed to register inside handler in previous impl?
	// Let's look at partner_handler.go.
	// Actually partner_handler seemed to just have methods. Main.go did wiring.
	// I will provide methods here.

	return handler
}

type createTemplateRequest struct {
	ReminderType    string                 `json:"reminderType"`
	TemplateName    string                 `json:"templateName"`
	TemplateContent string                 `json:"templateContent"`
	Version         string                 `json:"version"`
	Metadata        map[string]interface{} `json:"metadata"`
}

// Create godoc
// @Summary Create a new message template
// @Description Create a new message template for a partner
// @Tags templates
// @Accept json
// @Produce json
// @Param id path string true "Partner ID (Company ID)"
// @Param template body createTemplateRequest true "Template Request"
// @Success 201 {object} entity.MessageTemplate
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /partners/{id}/templates [post]
func (h *MessageTemplateHandler) Create(c echo.Context) error {
	partnerID := c.Param("id")
	var req createTemplateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	template := &entity.MessageTemplate{
		CompanyID:       partnerID,
		ReminderType:    entity.ReminderType(req.ReminderType),
		TemplateName:    req.TemplateName,
		TemplateContent: req.TemplateContent,
		Version:         req.Version,
		Metadata:        req.Metadata,
		IsActive:        true,
	}

	if err := h.mtUsecase.Create(c.Request().Context(), template); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, template)
}

// GetByPartner godoc
// @Summary Get all templates for a partner
// @Description Get all active templates for a partner
// @Tags templates
// @Accept json
// @Produce json
// @Param id path string true "Partner ID (Company ID)"
// @Success 200 {array} entity.MessageTemplate
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /partners/{id}/templates [get]
func (h *MessageTemplateHandler) GetByPartner(c echo.Context) error {
	partnerID := c.Param("id")

	// Authorization Check
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	role := claims["role"].(string)
	userCompanyID := claims["companyId"].(string)

	if role == "partner" && userCompanyID != partnerID {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden accessing other partner data"})
	}

	templates, err := h.mtUsecase.GetByCompany(c.Request().Context(), partnerID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, templates)
}

func (h *MessageTemplateHandler) RegisterRoutes(e *echo.Group) {
	// Group under partners or separate?
	// Given the path /partners/:id/templates, it's cleaner to just register directly or use the same group if passed.
	// But Echo doesn't easily share groups across handlers unless passed.
	// I'll just register full paths.
	e.POST("/partners/:id/templates", h.Create)
	e.GET("/partners/:id/templates", h.GetByPartner)
}
