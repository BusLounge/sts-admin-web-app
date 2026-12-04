package models

import (
	"time"

	"github.com/google/uuid"
)

type BusServicePricing struct {
	ID                 uuid.UUID `json:"id"`
	PlanCode           string    `json:"plan_code"`
	PlanName           string    `json:"plan_name"`
	Description        *string   `json:"description,omitempty"`
	PricePerTrip       float64   `json:"price_per_trip"`
	AssistanceLevel    string    `json:"assistance_level"`
	AssistanceFeatures []string  `json:"assistance_features"`
	Version            int       `json:"version"`
	Status             string    `json:"status"`
	CreatedByAdminID   uuid.UUID `json:"created_by_admin_id"`
	CreatedByAdminName string    `json:"created_by_admin_name,omitempty"`
	ActiveOwnersCount  int       `json:"active_owners_count"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type CreateServicePricingRequest struct {
	PlanCode           string   `json:"plan_code" binding:"required"`
	PlanName           string   `json:"plan_name" binding:"required"`
	Description        *string  `json:"description"`
	PricePerTrip       float64  `json:"price_per_trip"`
	AssistanceLevel    string   `json:"assistance_level"`
	AssistanceFeatures []string `json:"assistance_features"`
	PublishImmediately bool     `json:"publish_immediately"`
}

type UpdateServicePricingRequest struct {
	PlanCode           string   `json:"plan_code" binding:"required"`
	PlanName           string   `json:"plan_name" binding:"required"`
	Description        *string  `json:"description"`
	PricePerTrip       float64  `json:"price_per_trip"`
	AssistanceLevel    string   `json:"assistance_level"`
	AssistanceFeatures []string `json:"assistance_features"`
}

type BusOwnerPricingAgreementView struct {
	AgreementID        *uuid.UUID `json:"agreement_id,omitempty"`
	BusOwnerID         uuid.UUID  `json:"bus_owner_id"`
	UserID             *uuid.UUID `json:"user_id,omitempty"`
	CompanyName        string     `json:"company_name"`
	ContactPerson      string     `json:"contact_person"`
	BusinessEmail      string     `json:"business_email"`
	BusinessPhone      string     `json:"business_phone"`
	LicenseNumber      string     `json:"license_number"`
	VerificationStatus string     `json:"verification_status"`
	TotalBuses         int        `json:"total_buses"`
	PricingID          *uuid.UUID `json:"pricing_id,omitempty"`
	PlanCode           *string    `json:"plan_code,omitempty"`
	PlanName           *string    `json:"plan_name,omitempty"`
	PricePerTrip       *float64   `json:"price_per_trip,omitempty"`
	AssistanceLevel    *string    `json:"assistance_level,omitempty"`
	AssistanceFeatures []string   `json:"assistance_features"`
	PricingStatus      *string    `json:"pricing_status,omitempty"`
	PricingVersion     *int       `json:"pricing_version,omitempty"`
	AgreementStatus    string     `json:"agreement_status"`
	AcceptedAt         *time.Time `json:"accepted_at,omitempty"`
	EffectiveFrom      *time.Time `json:"effective_from,omitempty"`
	EndedAt            *time.Time `json:"ended_at,omitempty"`
}

type AcceptServicePricingRequest struct {
	BusOwnerID       string `json:"bus_owner_id" binding:"required"`
	PricingID        string `json:"pricing_id" binding:"required"`
	AcceptedByUserID string `json:"accepted_by_user_id"`
}
