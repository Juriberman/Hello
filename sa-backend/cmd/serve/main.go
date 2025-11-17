package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/database"
	"github.com/mairuu/sa-backend/internal/handlers"
	"github.com/mairuu/sa-backend/internal/middlewares"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/internal/ws"
	"github.com/mairuu/sa-backend/pkg/bus"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"go.uber.org/dig"
	"gorm.io/gorm"
)

type App struct {
	Router *gin.Engine
}

type AppParams struct {
	dig.In

	WebSocketManager *ws.WebSocketManager

	PassengerHandler       *handlers.PassengerHandler
	PassengerStatusHandler *handlers.PassengerStatusHandler

	UserHandler       *handlers.UserHandler
	RoleHandler       *handlers.RoleHandler
	PermissionHandler *handlers.PermissionHandler
	AuthHandler       *handlers.AuthHandler
	RBACHandler       *handlers.RBACHandler

	StaffHandler         *handlers.StaffHandler
	StaffStatusHandler   *handlers.StaffStatusHandler
	BaggageHandler       *handlers.BaggageHandler
	BaggageStatusHandler *handlers.BaggageStatusHandler
	BaggageTypeHandler   *handlers.BaggageTypeHandler

	VehicleTypeHandler   *handlers.VehicleTypeHandler
	VehicleStatusHandler *handlers.VehicleStatusHandler
	VehicleHandler       *handlers.VehicleHandler
	StationHandler       *handlers.StationHandler
	RouteHandler         *handlers.RouteHandler
	TripHandler          *handlers.TripHandler
	SeatHandler          *handlers.SeatHandler

	PaymentHandler        *handlers.PaymentHandler
	PromotionHandler      *handlers.PromotionHandler
	PromotionUsageHandler *handlers.PromotionUsageHandler

	BookingHandler        *handlers.BookingHandler
	BookingSeatsHandler   *handlers.BookingSeatHandler
	FeedbackHandler       *handlers.FeedbackHandler
	FeedbackTypeHandler   *handlers.FeedbackTypeHandler
	FeedbackStatusHandler *handlers.FeedbackStatusHandler

	CORSMiddleware *middlewares.CORSMiddleware
	AuthMiddleware *middlewares.AuthMiddleware
	RBACMiddleware *middlewares.RBACMiddleware
}

type RouteConfig struct {
	Resource string
	Handler  handlers.CRUDHandler
}

func registerResourceRoutes(api *gin.RouterGroup, resourceName string, handler handlers.CRUDHandler, rbac *middlewares.RBACMiddleware) {
	group := api.Group(resourceName)
	{
		group.POST("", rbac.RequirePermission(resourceName, "create"), handler.Create)
		group.GET("", rbac.RequirePermission(resourceName, "read"), handler.List)
		group.GET("/:id", rbac.RequirePermission(resourceName, "read"), handler.Get)
		group.PATCH("/:id", rbac.RequirePermission(resourceName, "update"), handler.Update)
		group.DELETE("", rbac.RequirePermission(resourceName, "delete"), handler.DeleteMany)
		group.DELETE("/:id", rbac.RequirePermission(resourceName, "delete"), handler.Delete)
	}
}

func NewApp(p AppParams) *App {
	router := gin.Default()
	router.Use(p.CORSMiddleware.CORS())

	auth := router.Group("auth")
	{
		auth.POST("/login", p.AuthHandler.Login)
		auth.POST("/register", p.AuthHandler.Register)
	}

	api := router.Group("api")

	cruds := api.Group("")
	cruds.Use(p.AuthMiddleware.RequiredAuth())

	resources := []RouteConfig{
		{Resource: "users", Handler: p.UserHandler},
		{Resource: "passengers", Handler: p.PassengerHandler},
		{Resource: "passenger_statuses", Handler: p.PassengerStatusHandler},

		{Resource: "staffs", Handler: p.StaffHandler},
		{Resource: "staff_statuses", Handler: p.StaffStatusHandler},
		{Resource: "baggages", Handler: p.BaggageHandler},
		{Resource: "baggage_types", Handler: p.BaggageTypeHandler},
		{Resource: "baggage_statuses", Handler: p.BaggageStatusHandler},

		{Resource: "vehicle_types", Handler: p.VehicleTypeHandler},
		{Resource: "vehicle_statuses", Handler: p.VehicleStatusHandler},
		{Resource: "vehicles", Handler: p.VehicleHandler},
		{Resource: "stations", Handler: p.StationHandler},
		{Resource: "routes", Handler: p.RouteHandler},
		{Resource: "trips", Handler: p.TripHandler},
		{Resource: "seats", Handler: p.SeatHandler},

		{Resource: "payments", Handler: p.PaymentHandler},
		{Resource: "promotions", Handler: p.PromotionHandler},

		{Resource: "bookings", Handler: p.BookingHandler},
		{Resource: "booking_seats", Handler: p.BookingSeatsHandler},
		{Resource: "feedbacks", Handler: p.FeedbackHandler},
		{Resource: "feedback_types", Handler: p.FeedbackTypeHandler},
		{Resource: "feedback_statuses", Handler: p.FeedbackStatusHandler},
	}

	for _, config := range resources {
		registerResourceRoutes(cruds, config.Resource, config.Handler, p.RBACMiddleware)
	}

	{
		cruds.GET("/users/profile", p.UserHandler.GetProfile)
		cruds.PUT("/users/profile", p.UserHandler.UpdateProfile)
		cruds.GET("/users/bookings", p.UserHandler.GetBookings)

		cruds.POST("/bookings/:booking_id/promotions/:promotion_id/use", p.PromotionUsageHandler.Use)
		cruds.POST("/bookings/:booking_id/payments", p.RBACMiddleware.RequirePermission("payments", "create"), p.PaymentHandler.CreatePaymentForBooking)
		cruds.POST("/trips/:id/start", p.RBACMiddleware.RequirePermission("trips", "update"), p.TripHandler.StartTrip)
		cruds.POST("/trips/:id/complete", p.RBACMiddleware.RequirePermission("trips", "update"), p.TripHandler.CompleteTrip)
		cruds.POST("/trips/:id/cancel", p.RBACMiddleware.RequirePermission("trips", "update"), p.TripHandler.CancelTrip)
	}

	// admin only routes
	{
		roles := cruds.Group("roles")
		roles.Use(p.RBACMiddleware.RequireRole("admin"))
		{
			roles.POST("", p.RoleHandler.CreateRole)
			roles.GET("", p.RoleHandler.GetRoles)
			roles.GET("/:id", p.RoleHandler.GetRole)
			roles.PATCH("/:id", p.RoleHandler.UpdateRole)
			roles.DELETE("/:id", p.RoleHandler.DeleteRole)
			roles.POST("/:id/permissions", p.RoleHandler.AssignPermissions)
		}

		permissions := cruds.Group("permissions")
		permissions.Use(p.RBACMiddleware.RequireRole("admin"))
		{
			permissions.POST("", p.PermissionHandler.CreatePermission)
			permissions.GET("", p.PermissionHandler.GetPermissions)
			permissions.GET("/:id", p.PermissionHandler.GetPermission)
		}

		rbacGroup := cruds.Group("rbac")
		rbacGroup.Use(p.RBACMiddleware.RequireRole("admin"))
		{
			rbacGroup.POST("/users/:user_id/roles", p.RBACHandler.AssignRolesToUser)
			rbacGroup.DELETE("/users/:user_id/roles/:role_id", p.RBACHandler.RemoveRoleFromUser)
			rbacGroup.GET("/users/:user_id/permissions", p.RBACHandler.GetUserPermissions)
		}
	}

	public := api.Group("public")
	public.Use(p.AuthMiddleware.OptionalAuth())

	{
		public.GET("/feedback_types", p.FeedbackTypeHandler.List)
		public.POST("/feedbacks", p.FeedbackHandler.Create)

		public.GET("/routes", p.RouteHandler.GetRoutes)

		public.GET("/trips", p.TripHandler.GetTrips)
		public.GET("/trips/:id/seat-layout", p.TripHandler.GetSeatLayout)

		public.POST("/bookings", p.BookingHandler.DraftBooking)
		public.POST("/bookings/:id", p.BookingHandler.FinalizeBooking)
		public.GET("/bookings/:id/summary", p.BookingHandler.GetBookingSummary)
		public.POST("/bookings/:id/promotion/apply", p.BookingHandler.ApplyPromotion)
		public.POST("/bookings/:id/payments", p.PaymentHandler.CreatePaymentForBooking)
	}

	router.POST("/api/payment/process", p.PaymentHandler.ProcessPayment)
	router.GET("/api/bookings/progress", p.WebSocketManager.HandleWebSocket)

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	return &App{Router: router}
}

func buildContainer(db *gorm.DB) (*dig.Container, error) {
	container := dig.New()

	// database connection
	container.Provide(func() *gorm.DB { return db })

	// core dependencies
	container.Provide(func(db *gorm.DB) (*dynamicquery.Registry, error) {
		return dynamicquery.NewRegistry(db, models.AllDBModels)
	})
	container.Provide(dynamicquery.NewParser)
	container.Provide(dynamicquery.NewQueryFactory)
	container.Provide(handlers.NewQueryOptionBuilder)

	container.Provide(bus.NewBus)

	container.Provide(func(bus *bus.Bus) *ws.WebSocketManager {
		wsm := ws.NewWebSocketManager()
		wsm.SubscribeToEvents(bus)
		return wsm
	})

	// repositories
	container.Provide(repositories.NewPassengerRepository)
	container.Provide(repositories.NewPassengerStatusRepository)

	container.Provide(repositories.NewUserRepository)
	container.Provide(repositories.NewRoleRepository)
	container.Provide(repositories.NewPermissionRepository)

	container.Provide(repositories.NewStaffRepository)
	container.Provide(repositories.NewStaffStatusRepository)
	container.Provide(repositories.NewBaggageRepository)
	container.Provide(repositories.NewBaggageTypeRepository)
	container.Provide(repositories.NewBaggageStatusRepository)

	container.Provide(repositories.NewVehicleTypeRepository)
	container.Provide(repositories.NewVehicleStatusRepository)
	container.Provide(repositories.NewVehicleRepository)
	container.Provide(repositories.NewStationRepository)
	container.Provide(repositories.NewRouteRepository)
	container.Provide(repositories.NewTripRepository)
	container.Provide(repositories.NewTripStaffRepository)
	container.Provide(repositories.NewSeatRepository)

	container.Provide(repositories.NewPaymentRepository)
	container.Provide(repositories.NewPromotionRepository)
	container.Provide(repositories.NewPromotionUsageRepository)

	container.Provide(repositories.NewBookingRepository)
	container.Provide(repositories.NewBookingSeatsRepository)
	container.Provide(repositories.NewFeedbackRepository)
	container.Provide(repositories.NewFeedbackTypeRepository)
	container.Provide(repositories.NewFeedbackStatusRepository)

	// services
	container.Provide(services.NewPassengerService)
	container.Provide(services.NewPassengerStatusService)

	container.Provide(services.NewUserService)
	container.Provide(services.NewRoleService)
	container.Provide(services.NewPermissionService)
	container.Provide(services.NewAuthService)
	container.Provide(services.NewRBACService)

	container.Provide(services.NewStaffService)
	container.Provide(services.NewStaffStatusService)
	container.Provide(services.NewBaggageService)
	container.Provide(services.NewBaggageTypeService)
	container.Provide(services.NewBaggageStatusService)

	container.Provide(services.NewVehicleTypeService)
	container.Provide(services.NewVehicleStatusService)
	container.Provide(services.NewVehicleService)
	container.Provide(services.NewStationService)
	container.Provide(services.NewRouteService)
	container.Provide(services.NewTripService)
	container.Provide(services.NewSeatService)

	container.Provide(services.NewPaymentService)
	container.Provide(services.NewPromotionService)
	container.Provide(services.NewPromotionUsageService)

	container.Provide(services.NewBookingService)
	container.Provide(services.NewBookingSeatService)
	container.Provide(services.NewFeedbackService)
	container.Provide(services.NewFeedbackTypeService)
	container.Provide(services.NewFeedbackStatusService)

	// handlers
	container.Provide(handlers.NewPassengerHandler)
	container.Provide(handlers.NewPassengerStatusHandler)

	container.Provide(handlers.NewUserHandler)
	container.Provide(handlers.NewRoleHandler)
	container.Provide(handlers.NewPermissionHandler)
	container.Provide(handlers.NewAuthHandler)
	container.Provide(handlers.NewRBACHandler)

	container.Provide(handlers.NewStaffHandler)
	container.Provide(handlers.NewStaffStatusHandler)
	container.Provide(handlers.NewBaggageHandler)
	container.Provide(handlers.NewBaggageTypeHandler)
	container.Provide(handlers.NewBaggageStatusHandler)

	container.Provide(handlers.NewVehicleTypeHandler)
	container.Provide(handlers.NewVehicleStatusHandler)
	container.Provide(handlers.NewVehicleHandler)
	container.Provide(handlers.NewStationHandler)
	container.Provide(handlers.NewRouteHandler)
	container.Provide(handlers.NewTripHandler)
	container.Provide(handlers.NewSeatHandler)

	container.Provide(handlers.NewPaymentHandler)
	container.Provide(handlers.NewPromotionHandler)
	container.Provide(handlers.NewPromotionUsageHandler)

	container.Provide(handlers.NewBookingHandler)
	container.Provide(handlers.NewBookingSeatHandler)
	container.Provide(handlers.NewFeedbackHandler)
	container.Provide(handlers.NewFeedbackTypeHandler)
	container.Provide(handlers.NewFeedbackStatusHandler)

	// middlewares
	container.Provide(middlewares.NewCORSMiddleware)
	container.Provide(middlewares.NewAuthMiddleware)
	container.Provide(middlewares.NewRBACMiddleware)

	container.Provide(NewApp)

	return container, nil
}

func initializeApp(db *gorm.DB) (*App, error) {
	container, err := buildContainer(db)
	if err != nil {
		return nil, err
	}

	var app *App
	err = container.Invoke(func(a *App) {
		app = a
	})

	return app, err
}

func main() {
	db, err := database.Connect("run/test.db", models.AllDBModels)
	if err != nil {
		log.Fatalf("failed to connect database: %v\n", err)
	}

	app, err := initializeApp(db)
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}

	if err := app.Router.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
