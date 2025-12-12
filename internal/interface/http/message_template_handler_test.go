package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"partner-service/internal/domain/entity"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUsecase
type MockMessageTemplateUsecase struct {
	mock.Mock
}

func (m *MockMessageTemplateUsecase) Create(ctx context.Context, template *entity.MessageTemplate) error {
	args := m.Called(ctx, template)
	return args.Error(0)
}

func (m *MockMessageTemplateUsecase) GetByCompany(ctx context.Context, companyID string) ([]*entity.MessageTemplate, error) {
	args := m.Called(ctx, companyID)
	return args.Get(0).([]*entity.MessageTemplate), args.Error(1)
}

func (m *MockMessageTemplateUsecase) GetByID(ctx context.Context, id string) (*entity.MessageTemplate, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*entity.MessageTemplate), args.Error(1)
}

func (m *MockMessageTemplateUsecase) Update(ctx context.Context, template *entity.MessageTemplate) error {
	args := m.Called(ctx, template)
	return args.Error(0)
}

func (m *MockMessageTemplateUsecase) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestGetByPartner_Authorization(t *testing.T) {
	e := echo.New()
	mockUsecase := new(MockMessageTemplateUsecase)
	handler := NewMessageTemplateHandler(e, mockUsecase)

	tests := []struct {
		name           string
		tokenRole      string
		tokenCompanyID string
		paramID        string
		expectedStatus int
	}{
		{
			name:           "Admin Access - Allowed",
			tokenRole:      "admin",
			tokenCompanyID: "",
			paramID:        "company123",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Owner Access - Allowed",
			tokenRole:      "partner",
			tokenCompanyID: "company123",
			paramID:        "company123",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Other Partner Access - Forbidden",
			tokenRole:      "partner",
			tokenCompanyID: "otherCompany",
			paramID:        "company123",
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/partners/"+tt.paramID+"/templates", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetPath("/partners/:id/templates")
			c.SetParamNames("id")
			c.SetParamValues(tt.paramID)

			// Mock JWT Token
			token := jwt.New(jwt.SigningMethodHS256)
			claims := token.Claims.(jwt.MapClaims)
			claims["role"] = tt.tokenRole
			claims["companyId"] = tt.tokenCompanyID
			c.Set("user", token)

			// Mock Usecase response if allowed
			if tt.expectedStatus == http.StatusOK {
				mockUsecase.On("GetByCompany", mock.Anything, tt.paramID).Return([]*entity.MessageTemplate{}, nil).Once()
			}

			err := handler.GetByPartner(c)
			if tt.expectedStatus != http.StatusOK {
				// Handler returns error for forbidden, usually handled by middleware but here direct
				// OR handler returns c.JSON(Forbidden)
				// My implementation returns c.JSON(Forbidden) which returns nil error usually?
				// wait, if I return c.JSON(), err is nil.
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expectedStatus, rec.Code)
		})
	}
}
