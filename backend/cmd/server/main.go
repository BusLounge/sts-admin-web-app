package main

import (
	"log"
	"sts-backend/internal/config"
	"sts-backend/internal/database"
	"sts-backend/internal/handlers"
	"sts-backend/internal/services"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()
	database.Init(cfg)

	// Initialize auth handlers with email service
	handlers.InitAuthHandlers(cfg)

	// Initialize complaint service with escalation support
	services.InitComplaintService(database.DB, cfg)

	// Test Database connection
	err := database.DB.Ping()
	if err != nil {
		log.Printf("Database Connection Check: %v", err)
	} else {
		log.Println("Database Connection Check: Successfully connected!")
	}

	// Initialize escalation scheduler (runs every hour)
	escalationScheduler := services.NewEscalationScheduler(database.DB, cfg, 1*time.Hour)
	escalationScheduler.Start()
	log.Println("✅ Complaint escalation scheduler started (runs every 1 hour)")

	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Basic health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// API Routes
	api := r.Group("/api")
	{
		// Admin authentication routes
		adminAuth := api.Group("/admin/auth")
		{
			adminAuth.POST("/login", handlers.AdminLogin)
			adminAuth.POST("/logout", handlers.AdminLogout)
			adminAuth.POST("/refresh", handlers.RefreshAccessToken)
			adminAuth.GET("/profile", handlers.AdminProfile)
			adminAuth.GET("/bootstrap-status", handlers.GetBootstrapStatus)

			// Password reset routes
			adminAuth.POST("/forgot-password", handlers.RequestPasswordReset)
			adminAuth.POST("/verify-reset-token", handlers.VerifyResetToken)
			adminAuth.POST("/reset-password", handlers.ResetPassword)
		}

		// User management routes (super admin only)
		adminUsers := api.Group("/admin/users")
		adminUsers.Use(handlers.RequireSuperAdmin)
		{
			adminUsers.POST("", handlers.CreateUser)
			adminUsers.GET("", handlers.GetAllUsers)
			adminUsers.PUT("/:id", handlers.UpdateUser)
			adminUsers.DELETE("/:id", handlers.DeleteUser)
		}

		adminAccess := api.Group("/admin/access-controls")
		adminAccess.Use(handlers.RequireSuperAdmin)
		{
			adminAccess.GET("/admin-users/:id/permissions", handlers.GetAdminUserPermissions)
			adminAccess.PUT("/admin-users/:id/permissions", handlers.UpdateAdminUserPermissions)
			adminAccess.GET("/app-users/:id/permissions", handlers.GetAppUserPermissions)
			adminAccess.PUT("/app-users/:id/permissions", handlers.UpdateAppUserPermissions)
		}

		// Lounge routes
		api.GET("/lounges", handlers.RequireAdminPermission("lounges.read"), handlers.GetLounges)
		api.GET("/lounges/pending", handlers.RequireAdminPermission("lounges.verify"), handlers.GetPendingLounges)
		api.GET("/lounges/:id", handlers.RequireAdminPermission("lounges.read"), handlers.GetLoungeById)
		api.POST("/lounges", handlers.RequireAdminPermission("lounges.write"), handlers.CreateLounge)
		api.PUT("/lounges/:id", handlers.RequireAdminPermission("lounges.write"), handlers.UpdateLounge)
		api.PUT("/lounges/:id/verify", handlers.RequireAdminPermission("lounges.verify"), handlers.VerifyLounge)
		api.DELETE("/lounges/:id", handlers.RequireAdminPermission("lounges.write"), handlers.DeleteLounge)

		// Lounge Owner routes
		api.GET("/lounge-owners/pending", handlers.RequireAdminPermission("lounge_owners.verify"), handlers.GetPendingLoungeOwners)
		api.GET("/lounge-owners/:id", handlers.RequireAdminPermission("lounge_owners.read"), handlers.GetLoungeOwnerById)
		api.PUT("/lounge-owners/:id/verify", handlers.RequireAdminPermission("lounge_owners.verify"), handlers.VerifyLoungeOwner)

		// Bus routes
		api.GET("/buses", handlers.RequireAdminPermission("buses.read"), handlers.GetBuses)
		api.GET("/buses/pending", handlers.RequireAdminPermission("buses.verify"), handlers.GetPendingBuses)
		api.GET("/buses/:id", handlers.RequireAdminPermission("buses.read"), handlers.GetBusById)
		api.POST("/buses", handlers.RequireAdminPermission("buses.write"), handlers.CreateBus)
		api.PUT("/buses/:id", handlers.RequireAdminPermission("buses.write"), handlers.UpdateBus)
		api.PUT("/buses/:id/verify", handlers.RequireAdminPermission("buses.verify"), handlers.VerifyBus)

		// Bus Owner routes
		api.GET("/bus-owners", handlers.RequireAdminPermission("bus_owners.read"), handlers.GetBusOwners)
		api.GET("/bus-owners/pending", handlers.RequireAdminPermission("bus_owners.verify"), handlers.GetPendingBusOwners)
		api.GET("/bus-owners/:id", handlers.RequireAdminPermission("bus_owners.read"), handlers.GetBusOwnerById)
		api.POST("/bus-owners", handlers.RequireAdminPermission("bus_owners.write"), handlers.CreateBusOwner)
		api.PUT("/bus-owners/:id", handlers.RequireAdminPermission("bus_owners.write"), handlers.UpdateBusOwner)
		api.PUT("/bus-owners/:id/verify", handlers.RequireAdminPermission("bus_owners.verify"), handlers.VerifyBusOwner)
		api.DELETE("/bus-owners/:id", handlers.RequireAdminPermission("bus_owners.write"), handlers.DeleteBusOwner)

		// Driver routes
		api.GET("/drivers", handlers.RequireAdminPermission("drivers.read"), handlers.GetDrivers)
		api.GET("/drivers/pending", handlers.RequireAdminPermission("drivers.verify"), handlers.GetPendingDrivers)
		api.GET("/drivers/:id", handlers.RequireAdminPermission("drivers.read"), handlers.GetDriverById)
		api.POST("/drivers", handlers.RequireAdminPermission("drivers.write"), handlers.CreateDriver)
		api.PUT("/drivers/:id", handlers.RequireAdminPermission("drivers.write"), handlers.UpdateDriver)
		api.PUT("/drivers/:id/verify", handlers.RequireAdminPermission("drivers.verify"), handlers.VerifyDriver)

		// Conductor routes
		api.GET("/conductors", handlers.RequireAdminPermission("conductors.read"), handlers.GetConductors)
		api.GET("/conductors/pending", handlers.RequireAdminPermission("conductors.verify"), handlers.GetPendingConductors)
		api.GET("/conductors/:id", handlers.RequireAdminPermission("conductors.read"), handlers.GetConductorById)
		api.POST("/conductors", handlers.RequireAdminPermission("conductors.write"), handlers.CreateConductor)
		api.PUT("/conductors/:id", handlers.RequireAdminPermission("conductors.write"), handlers.UpdateConductor)
		api.PUT("/conductors/:id/verify", handlers.RequireAdminPermission("conductors.verify"), handlers.VerifyConductor)

		// Booking routes
		api.GET("/bookings", handlers.RequireAdminPermission("bookings.read"), handlers.GetBookings)
		api.GET("/bookings/status", handlers.RequireAdminPermission("bookings.read"), handlers.GetBookingsByStatus)
		api.GET("/bookings/search", handlers.RequireAdminPermission("bookings.read"), handlers.SearchBookings)
		api.POST("/bookings", handlers.RequireAdminPermission("bookings.write"), handlers.CreateBooking)
		api.GET("/bookings/:id", handlers.RequireAdminPermission("bookings.read"), handlers.GetBookingByID)
		api.PUT("/bookings/:id", handlers.RequireAdminPermission("bookings.write"), handlers.UpdateBooking)
		api.PUT("/bookings/:id/status", handlers.RequireAdminPermission("bookings.write"), handlers.UpdateBookingStatus)
		api.PUT("/bookings/:id/payment", handlers.RequireAdminPermission("bookings.write"), handlers.UpdatePaymentStatus)
		api.DELETE("/bookings/:id", handlers.RequireAdminPermission("bookings.write"), handlers.CancelBooking)

		// Lounge Booking routes
		api.GET("/lounge-bookings", handlers.RequireAdminPermission("lounge_bookings.read"), handlers.GetLoungeBookings)
		api.GET("/lounge-bookings/:id", handlers.RequireAdminPermission("lounge_bookings.read"), handlers.GetLoungeBookingByID)
		api.POST("/lounge-bookings", handlers.RequireAdminPermission("lounge_bookings.write"), handlers.CreateLoungeBooking)
		api.PUT("/lounge-bookings/:id", handlers.RequireAdminPermission("lounge_bookings.write"), handlers.UpdateLoungeBooking)
		api.PATCH("/lounge-bookings/:id/payment-status", handlers.RequireAdminPermission("lounge_bookings.write"), handlers.UpdateLoungeBookingPaymentStatus)
		api.PATCH("/lounge-bookings/:id/booking-status", handlers.RequireAdminPermission("lounge_bookings.write"), handlers.UpdateLoungeBookingStatus)
		api.DELETE("/lounge-bookings/:id", handlers.RequireAdminPermission("lounge_bookings.write"), handlers.DeleteLoungeBooking)

		// Master Inventory routes
		api.GET("/admin/inventory/items", handlers.RequireAdminPermission("inventory.read"), handlers.GetMasterItems)
		api.GET("/admin/inventory/items/:id", handlers.RequireAdminPermission("inventory.read"), handlers.GetMasterItem)
		api.POST("/admin/inventory/items", handlers.RequireAdminPermission("inventory.write"), handlers.CreateMasterItem)
		api.PUT("/admin/inventory/items/:id", handlers.RequireAdminPermission("inventory.write"), handlers.UpdateMasterItem)
		api.PATCH("/admin/inventory/items/:id/status", handlers.RequireAdminPermission("inventory.write"), handlers.ToggleItemStatus)
		api.GET("/admin/inventory/categories", handlers.RequireAdminPermission("inventory.read"), handlers.GetCategories)
		api.POST("/admin/inventory/images", handlers.RequireAdminPermission("inventory.write"), handlers.UploadInventoryImage)

		// Complaint routes
		api.GET("/complaints", handlers.GetComplaints)
		api.GET("/complaints/pending-notifications", handlers.GetPendingComplaintNotifications)
		api.GET("/complaints/:id", handlers.GetComplaintById)
		api.GET("/complaints/:id/involved-parties", handlers.GetInvolvedParties)
		api.POST("/complaints/:id/resolve-customer", handlers.ResolveCustomerComplaint)
		api.POST("/complaints/:id/notify-parties", handlers.NotifyInvolvedParties)
		api.PUT("/complaints/:id/status", handlers.UpdateComplaintStatus)
		api.POST("/complaints/:id/escalate", handlers.RequireAdminPermission("complaints.escalate"), handlers.ManualEscalateComplaint)
		api.GET("/complaints/:id/escalation", handlers.GetComplaintEscalation)

		// Initialize escalation service for complaint handlers
		escalationSvc := services.NewEscalationService(database.DB, cfg)
		handlers.SetEscalationService(escalationSvc)

		// Escalation routes
		escalationHandler := handlers.NewEscalationHandler(database.DB, cfg)
		api.GET("/escalation/config", handlers.RequireAdminPermission("escalation.read"), escalationHandler.GetEscalationConfig)
		api.GET("/escalation/config/:category", handlers.RequireAdminPermission("escalation.read"), escalationHandler.GetEscalationConfigForCategory)
		api.GET("/escalation/complaint/:id", handlers.RequireAdminPermission("escalation.read"), escalationHandler.GetComplaintEscalation)
		api.GET("/escalation/complaint/:id/history", handlers.RequireAdminPermission("escalation.read"), escalationHandler.GetEscalationHistory)
		api.POST("/escalation/complaint/:id/escalate", handlers.RequireAdminPermission("escalation.manage"), escalationHandler.EscalateComplaint)
		api.POST("/escalation/complaint/:id/assign", handlers.RequireAdminPermission("escalation.manage"), escalationHandler.AssignComplaint)
		api.POST("/escalation/complaint/:id/initialize", handlers.RequireAdminPermission("escalation.manage"), escalationHandler.InitializeComplaintEscalation)
		api.GET("/escalation/stats", handlers.RequireAdminPermission("escalation.read"), escalationHandler.GetEscalationStats)

		// Placeholder endpoints used by frontend lounge TV widgets.
		api.GET("/tv/broadcasts", func(c *gin.Context) {
			c.JSON(200, gin.H{"items": []interface{}{}})
		})
		api.GET("/lounge-ads/lounge/:id", func(c *gin.Context) {
			c.JSON(200, gin.H{"items": []interface{}{}})
		})
		api.GET("/departures/lounge/:id", func(c *gin.Context) {
			c.JSON(200, gin.H{"items": []interface{}{}})
		})

		// Advertisement endpoints
		api.GET("/advertisements", handlers.GetAdvertisements)
		api.POST("/advertisements", handlers.CreateAdvertisement)
		api.PUT("/advertisements/:id", handlers.UpdateAdvertisement)
		api.DELETE("/advertisements/:id", handlers.DeleteAdvertisement)
		api.POST("/advertisements/upload-media", handlers.UploadMedia)

		api.GET("/advertisement-groups", handlers.GetAdvertisementGroups)
		api.POST("/advertisement-groups", handlers.CreateAdvertisementGroup)
		api.PUT("/advertisement-groups/:id", handlers.UpdateAdvertisementGroup)
		api.DELETE("/advertisement-groups/:id", handlers.DeleteAdvertisementGroup)

		// Route management endpoints
		routeHandler := handlers.NewRouteHandler(database.DB)
		api.GET("/routes", routeHandler.GetRoutes)
		api.GET("/routes/:id", routeHandler.GetRoute)
		api.GET("/routes/:id/stops", routeHandler.GetRouteStops)
		api.POST("/routes", routeHandler.CreateRoute)
		api.PUT("/routes/:id", routeHandler.UpdateRoute)
		api.DELETE("/routes/:id", routeHandler.DeleteRoute)

		// OTP Master endpoint
		api.GET("/otp-master", handlers.GetOTPMasterData)

		// Scheduled Trips (super admin only)
		scheduledTrips := api.Group("/trips")
		scheduledTrips.Use(handlers.RequireSuperAdmin)
		{
			scheduledTrips.GET("/scheduled", handlers.GetScheduledTrips)
			scheduledTrips.PATCH("/scheduled/:id/start", handlers.StartTrip)
			scheduledTrips.PATCH("/scheduled/:id/end", handlers.EndTrip)
		}

		// System Settings
		api.GET("/settings/notifications", handlers.GetNotificationSettings)
		api.PUT("/settings/notifications", handlers.UpdateNotificationSettings)

		// Webhooks
		api.POST("/webhooks/supabase", handlers.HandleSupabaseWebhook)
		// Settlements
		settlementHandler := handlers.NewSettlementHandler(database.DB)
		api.GET("/settlements/overview", handlers.RequireAdminPermission("settlements.read"), settlementHandler.GetOverview)
		api.GET("/settlements/wallet", handlers.RequireAdminPermission("settlements.read"), settlementHandler.GetWallet)
		api.POST("/settlements/process-now", settlementHandler.ProcessNow) // Automated trigger for Choreo scheduler
		api.GET("/settlements/special-requests", handlers.RequireAdminPermission("settlements.read"), settlementHandler.GetSpecialRequests)
		api.POST("/settlements/special-requests/:id/action", handlers.RequireAdminPermission("settlements.write"), settlementHandler.HandleSpecialRequestAction)
		api.GET("/settlements/batches/:id", handlers.RequireAdminPermission("settlements.read"), settlementHandler.GetBatchDetails)
		api.POST("/settlements/wallet/top-up", handlers.RequireAdminPermission("settlements.write"), settlementHandler.TopUpWallet)
		api.POST("/settlements/wallet/reserve", handlers.RequireAdminPermission("settlements.write"), settlementHandler.UpdateReserve)
		api.GET("/settlements/pricing-config", handlers.RequireAdminPermission("settlements.read"), settlementHandler.GetPricingConfig)
		api.PUT("/settlements/pricing-config", handlers.RequireAdminPermission("settlements.write"), settlementHandler.UpdatePricingConfig)
		api.GET("/public/ticket-pricing", settlementHandler.GetPublicTicketPricing)

		// Refunds Management
		refundHandler := handlers.NewRefundHandler(database.DB)
		api.GET("/refunds", handlers.RequireAdminPermission("refunds.read"), refundHandler.GetRefunds)
		api.GET("/refunds/stats", handlers.RequireAdminPermission("refunds.read"), refundHandler.GetRefundStats)
		api.GET("/refunds/:id", handlers.RequireAdminPermission("refunds.read"), refundHandler.GetRefundByID)
		api.POST("/refunds/:id/approve", handlers.RequireAdminPermission("refunds.write"), refundHandler.ApproveRefund)
		api.POST("/refunds/:id/reject", handlers.RequireAdminPermission("refunds.write"), refundHandler.RejectRefund)

		// Special Assistance & Bus Service Pricing Management
		servicePricingHandler := handlers.NewServicePricingHandler(database.DB)
		api.GET("/admin/service-pricing", handlers.RequireAdminPermission("pricing.read"), servicePricingHandler.ListAdminServicePricing)
		api.POST("/admin/service-pricing", handlers.RequireAdminPermission("pricing.write"), servicePricingHandler.CreateAdminServicePricing)
		api.PUT("/admin/service-pricing/:id", handlers.RequireAdminPermission("pricing.write"), servicePricingHandler.UpdateAdminServicePricing)
		api.POST("/admin/service-pricing/:id/publish", handlers.RequireAdminPermission("pricing.write"), servicePricingHandler.PublishAdminServicePricing)
		api.POST("/admin/service-pricing/:id/deactivate", handlers.RequireAdminPermission("pricing.write"), servicePricingHandler.DeactivateAdminServicePricing)
		api.GET("/admin/pricing-agreements", handlers.RequireAdminPermission("pricing.read"), servicePricingHandler.ListAdminPricingAgreements)

		// Bus Owner App Service Pricing Endpoints
		api.GET("/bus-owner/service-pricing", servicePricingHandler.ListPublishedServicePricing)
		api.POST("/bus-owner/pricing-agreements", servicePricingHandler.AcceptBusOwnerServicePricing)
	}

	// NOTE: Automated settlement scheduling is now handled by the standalone Choreo Scheduled Task (./cmd/settlement-task).
	// Manual trigger via POST /api/settlements/process-now remains active for the Admin Dashboard UI.

	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
