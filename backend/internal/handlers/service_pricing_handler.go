package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"sts-backend/internal/database"
	"sts-backend/internal/models"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ServicePricingHandler struct {
	repo *database.ServicePricingRepository
}

func NewServicePricingHandler(db *sql.DB) *ServicePricingHandler {
	return &ServicePricingHandler{
		repo: database.NewServicePricingRepository(db),
	}
}

// ListAdminServicePricing returns all pricing & special assistance options for the Admin UI Table 1.
func (h *ServicePricingHandler) ListAdminServicePricing(c *gin.Context) {
	status := c.Query("status")
	search := c.Query("search")

	items, err := h.repo.ListServicePricing(status, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"options": items})
}

// CreateAdminServicePricing creates a new pricing & special assistance option.
func (h *ServicePricingHandler) CreateAdminServicePricing(c *gin.Context) {
	adminID, err := GetAdminIDFromRequest(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var req models.CreateServicePricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	created, err := h.repo.CreateServicePricing(req, adminID)
	if err != nil {
		statusCode := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			statusCode = http.StatusConflict
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Service pricing option created successfully",
		"option":  created,
	})
}

// UpdateAdminServicePricing updates an option in place so subscribed bus owners update immediately.
func (h *ServicePricingHandler) UpdateAdminServicePricing(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid option ID"})
		return
	}

	var req models.UpdateServicePricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	updated, err := h.repo.UpdateServicePricing(id, req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Pricing option not found"})
			return
		}
		statusCode := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			statusCode = http.StatusConflict
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Service pricing option updated successfully",
		"option":  updated,
	})
}

// PublishAdminServicePricing publishes or reactivates an option for bus owner selection.
func (h *ServicePricingHandler) PublishAdminServicePricing(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid option ID"})
		return
	}

	updated, err := h.repo.UpdateServicePricingStatus(id, "published")
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Pricing option not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Service pricing option published successfully",
		"option":  updated,
	})
}

// DeactivateAdminServicePricing retires/deactivates an option instead of hard deleting it.
func (h *ServicePricingHandler) DeactivateAdminServicePricing(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid option ID"})
		return
	}

	updated, err := h.repo.UpdateServicePricingStatus(id, "retired")
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Pricing option not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Service pricing option deactivated successfully",
		"option":  updated,
	})
}

// ListAdminPricingAgreements lists bus owners with their active selected pricing option (Table 2).
func (h *ServicePricingHandler) ListAdminPricingAgreements(c *gin.Context) {
	search := c.Query("search")
	mode := c.Query("mode")
	pricingID := c.Query("pricing_id")

	agreements, err := h.repo.ListBusOwnerAgreements(search, mode, pricingID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"agreements": agreements})
}

// ListPublishedServicePricing returns published options available for Bus Owners to choose dynamically.
func (h *ServicePricingHandler) ListPublishedServicePricing(c *gin.Context) {
	items, err := h.repo.ListServicePricing("published", "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"options": items})
}

// AcceptBusOwnerServicePricing lets a bus owner select/accept a published option dynamically.
func (h *ServicePricingHandler) AcceptBusOwnerServicePricing(c *gin.Context) {
	var req models.AcceptServicePricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	busOwnerID, err := uuid.Parse(req.BusOwnerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid bus_owner_id"})
		return
	}
	pricingID, err := uuid.Parse(req.PricingID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pricing_id"})
		return
	}

	var acceptedBy *uuid.UUID
	if strings.TrimSpace(req.AcceptedByUserID) != "" {
		parsedUser, err := uuid.Parse(req.AcceptedByUserID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid accepted_by_user_id"})
			return
		}
		acceptedBy = &parsedUser
	}

	agreement, err := h.repo.AcceptServicePricing(busOwnerID, pricingID, acceptedBy)
	if err != nil {
		statusCode := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			statusCode = http.StatusNotFound
		} else if strings.Contains(err.Error(), "only published") {
			statusCode = http.StatusConflict
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "Pricing option accepted successfully",
		"agreement": agreement,
	})
}
