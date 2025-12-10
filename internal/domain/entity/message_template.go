package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ReminderType enum
type ReminderType string

const (
	ReminderTypeOnboarding  ReminderType = "ONBOARDING"
	ReminderTypeFlightAlert ReminderType = "FLIGHT_ALERT"
)

// MessageTemplate represents dynamic message templates stored in MongoDB
type MessageTemplate struct {
	ID              primitive.ObjectID     `bson:"_id,omitempty" json:"id,omitempty"`
	CompanyID       string                 `bson:"companyId" json:"companyId"`
	ReminderType    ReminderType           `bson:"reminderType" json:"reminderType"`
	TemplateName    string                 `bson:"templateName" json:"templateName"`
	TemplateContent string                 `bson:"templateContent" json:"templateContent"`
	IsActive        bool                   `bson:"isActive" json:"isActive"`
	Version         string                 `bson:"version" json:"version"`
	CreatedAt       time.Time              `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time              `bson:"updatedAt" json:"updatedAt"`
	Metadata        map[string]interface{} `bson:"metadata,omitempty" json:"metadata,omitempty"`
}

// NotificationImage represents dynamic image URLs stored in MongoDB
type NotificationImage struct {
	ID               primitive.ObjectID     `bson:"_id,omitempty" json:"id,omitempty"`
	CompanyID        string                 `bson:"companyId" json:"companyId"`
	ReminderType     ReminderType           `bson:"reminderType" json:"reminderType"`
	SegmentIndex     *int                   `bson:"segmentIndex,omitempty" json:"segmentIndex,omitempty"` // null for non-flight-alert types
	ImageUrl         string                 `bson:"imageUrl" json:"imageUrl"`
	ImageDescription string                 `bson:"imageDescription" json:"imageDescription"`
	IsActive         bool                   `bson:"isActive" json:"isActive"`
	Version          string                 `bson:"version" json:"version"`
	CreatedAt        time.Time              `bson:"createdAt" json:"createdAt"`
	UpdatedAt        time.Time              `bson:"updatedAt" json:"updatedAt"`
	Metadata         map[string]interface{} `bson:"metadata,omitempty" json:"metadata,omitempty"`
}

// TemplateData represents the data structure used for template rendering
type TemplateData struct {
	ContactFirstName  string                   `json:"contactFirstName"`
	ContactLastName   string                   `json:"contactLastName"`
	ProviderPnr       string                   `json:"providerPnr"`
	PassengerList     []TemplatePassenger      `json:"passengerList"`
	PhoneList         []TemplatePhoneContact   `json:"phoneList,omitempty"`
	Segments          []TemplateSegment        `json:"segments,omitempty"`
	Segment           *TemplateSegment         `json:"segment,omitempty"`           // For single segment (flight alerts)
	ChangedSegments   []TemplateChangedSegment `json:"changedSegments,omitempty"`   // For schedule changes
	CancelledSegments []TemplateSegment        `json:"cancelledSegments,omitempty"` // For cancellations
	ImageUrl          string                   `json:"imageUrl"`
}

// TemplatePassenger represents passenger data for templates
type TemplatePassenger struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Title     string `json:"title"`
}

// TemplatePhoneContact represents phone contact data for templates
type TemplatePhoneContact struct {
	Phone     string `json:"phone"`
	LastName  string `json:"lastName"`
	FirstName string `json:"firstName"`
}

// TemplateSegment represents flight segment data for templates
type TemplateSegment struct {
	SegmentIndex         int    `json:"segmentIndex"`
	FlightNumber         string `json:"flightNumber"`
	Class                string `json:"class"`
	Status               string `json:"status"`
	DepartureAirport     string `json:"departureAirport"`
	ArrivalAirport       string `json:"arrivalAirport"`
	DepartureAirportName string `json:"departureAirportName,omitempty"`
	ArrivalAirportName   string `json:"arrivalAirportName,omitempty"`
	DepartureCityName    string `json:"departureCityName,omitempty"`
	ArrivalCityName      string `json:"arrivalCityName,omitempty"`
	DepartureTimeLocal   string `json:"departureTimeLocal"`
	ArrivalTimeLocal     string `json:"arrivalTimeLocal"`
	DepartureTimeUtc     string `json:"departureTimeUtc,omitempty"`
	ArrivalTimeUtc       string `json:"arrivalTimeUtc,omitempty"`
	AirlineName          string `json:"airlineName,omitempty"`
	Aircraft             string `json:"aircraft,omitempty"`
}

// TemplateChangedSegment represents changed flight segment data for schedule change templates
type TemplateChangedSegment struct {
	SegmentIndex          int    `json:"segmentIndex"`
	FlightNumber          string `json:"flightNumber"`
	DepartureAirportName  string `json:"departureAirportName"`
	DepartureAirportCode  string `json:"departureAirportCode"`
	DepartureCity         string `json:"departureCity"`
	ArrivalAirportName    string `json:"arrivalAirportName"`
	ArrivalAirportCode    string `json:"arrivalAirportCode"`
	ArrivalCity           string `json:"arrivalCity"`
	OldDepartureLocalTime string `json:"oldDepartureLocalTime"`
	NewDepartureLocalTime string `json:"newDepartureLocalTime"`
	OldArrivalLocalTime   string `json:"oldArrivalLocalTime"`
	NewArrivalLocalTime   string `json:"newArrivalLocalTime"`
	AirlineName           string `json:"airlineName,omitempty"`
}

// IsValidForReminderType checks if the template is valid for the specified reminder type
func (mt *MessageTemplate) IsValidForReminderType(reminderType ReminderType) bool {
	return mt.IsActive && mt.ReminderType == reminderType
}

// IsValidForCompany checks if the template is valid for the specified company and reminder type
func (mt *MessageTemplate) IsValidForCompany(companyID string, reminderType ReminderType) bool {
	return mt.IsActive && mt.CompanyID == companyID && mt.ReminderType == reminderType
}

// GetMetadataValue returns a metadata value by key
func (mt *MessageTemplate) GetMetadataValue(key string) (interface{}, bool) {
	if mt.Metadata == nil {
		return nil, false
	}
	value, exists := mt.Metadata[key]
	return value, exists
}

// SetMetadataValue sets a metadata value
func (mt *MessageTemplate) SetMetadataValue(key string, value interface{}) {
	if mt.Metadata == nil {
		mt.Metadata = make(map[string]interface{})
	}
	mt.Metadata[key] = value
	mt.UpdatedAt = time.Now().UTC()
}

// IsValidForSegment checks if the image is valid for the specified segment
func (ni *NotificationImage) IsValidForSegment(reminderType ReminderType, segmentIndex *int) bool {
	if !ni.IsActive || ni.ReminderType != reminderType {
		return false
	}

	// For flight alerts, check segment index
	if reminderType == ReminderTypeFlightAlert {
		if ni.SegmentIndex == nil || segmentIndex == nil {
			return false
		}
		return *ni.SegmentIndex == *segmentIndex
	}

	// For other reminder types, segment index should be null
	return ni.SegmentIndex == nil
}

// IsValidForCompanyAndSegment checks if the image is valid for the specified company and segment
func (ni *NotificationImage) IsValidForCompanyAndSegment(companyID string, reminderType ReminderType, segmentIndex *int) bool {
	if !ni.IsActive || ni.CompanyID != companyID || ni.ReminderType != reminderType {
		return false
	}

	// For flight alerts, check segment index
	if reminderType == ReminderTypeFlightAlert {
		if ni.SegmentIndex == nil || segmentIndex == nil {
			return false
		}
		return *ni.SegmentIndex == *segmentIndex
	}

	// For other reminder types, segment index should be null
	return ni.SegmentIndex == nil
}

// GetColorTheme returns the color theme from metadata
func (ni *NotificationImage) GetColorTheme() string {
	if ni.Metadata != nil {
		if theme, exists := ni.Metadata["colorTheme"]; exists {
			if themeStr, ok := theme.(string); ok {
				return themeStr
			}
		}
	}
	return "default"
}

// GetDimensions returns the image dimensions from metadata
func (ni *NotificationImage) GetDimensions() string {
	if ni.Metadata != nil {
		if dims, exists := ni.Metadata["dimensions"]; exists {
			if dimsStr, ok := dims.(string); ok {
				return dimsStr
			}
		}
	}
	return "unknown"
}

// SetImageMetadata sets common image metadata
func (ni *NotificationImage) SetImageMetadata(colorTheme, dimensions, author string) {
	if ni.Metadata == nil {
		ni.Metadata = make(map[string]interface{})
	}

	ni.Metadata["colorTheme"] = colorTheme
	ni.Metadata["dimensions"] = dimensions
	ni.Metadata["author"] = author
	ni.UpdatedAt = time.Now().UTC()
}

// Functions commented out due to missing dependencies
// func CreateOnboardingTemplateData...
// func CreateFlightAlertTemplateData...
// func convertToTemplateSegment...
