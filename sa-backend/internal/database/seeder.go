package database

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"time"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Seed(db *gorm.DB) {
	if err := seedRBACData(db); err != nil {
		log.Printf("Warning: Failed to seed RBAC data: %v", err)
	} else {
		log.Println("RBAC data seeded successfully")
	}

	if err := seedUsers(db); err != nil {
		log.Printf("Warning: Failed to seed user: %v", err)
	} else {
		log.Println("users seeded successfully")
	}

	if err := seedPassengers(db); err != nil {
		log.Printf("Warning: Failed to seed passenger: %v", err)
	} else {
		log.Println("passengers seeded successfully")
	}

	if err := seedTransportData(db); err != nil {
		log.Printf("Warning: Failed to seed transport data: %v", err)
	} else {
		log.Println("transport data seeded successfully")
	}

	if err := seedPromotionData(db); err != nil {
		log.Printf("Warning: Failed to seed promotions: %v", err)
	} else {
		log.Println("promotions seeded successfully")
	}

	if err := seedFeedbackTypesData(db); err != nil {
		log.Printf("Warning: Failed to seed feedback types: %v", err)
	} else {
		log.Println("feedback types seeded successfully")
	}
	if err := seedFeedbackStatusesData(db); err != nil {
		log.Printf("Warning: Failed to seed feedback statuses: %v", err)
	} else {
		log.Println("feedback statuses seeded successfully")
	}
	if err := setInitialCurrentStation(db); err != nil {
		log.Printf("Warning: failed to set initial current station: %v", err)
	} else {
		log.Println("current station initialized for vehicles")
	}
}

func seedRBACData(db *gorm.DB) error {
	// 1) Ensure permissions exist
	perms := []models.Permission{
		{Name: "Create Users", Resource: "users", Action: "create", Description: "Create new users"},
		{Name: "Read Users", Resource: "users", Action: "read", Description: "View user information"},
		{Name: "Update Users", Resource: "users", Action: "update", Description: "Update user information"},
		{Name: "Delete Users", Resource: "users", Action: "delete", Description: "Delete users"},

		{Name: "Create Passengers", Resource: "passengers", Action: "create", Description: "Create new passengers"},
		{Name: "Read Passengers", Resource: "passengers", Action: "read", Description: "View passenger information"},
		{Name: "Update Passengers", Resource: "passengers", Action: "update", Description: "Update passenger information"},
		{Name: "Delete Passengers", Resource: "passengers", Action: "delete", Description: "Delete passengers"},

		{Name: "Create Passenger Statuses", Resource: "passenger_statuses", Action: "create", Description: "Create new passenger statuses"},
		{Name: "Read Passenger Statuses", Resource: "passenger_statuses", Action: "read", Description: "View passenger status information"},
		{Name: "Update Passenger statuses", Resource: "passenger_statuses", Action: "update", Description: "Update passenger status information"},
		{Name: "Delete Passenger Statuses", Resource: "passenger_statuses", Action: "delete", Description: "Delete passenger statuses"},

		{Name: "Create Staffs", Resource: "staffs", Action: "create", Description: "Create new staffs"},
		{Name: "Read Staffs", Resource: "staffs", Action: "read", Description: "View staff information"},
		{Name: "Update Staffs", Resource: "staffs", Action: "update", Description: "Update staff information"},
		{Name: "Delete Staffs", Resource: "staffs", Action: "delete", Description: "Delete staffs"},

		{Name: "Create Staff Statuses", Resource: "staff_statuses", Action: "create", Description: "Create staff statuses"},
		{Name: "Read Staff Statuses", Resource: "staff_statuses", Action: "read", Description: "View staff status information"},
		{Name: "Update Staff Statuses", Resource: "staff_statuses", Action: "update", Description: "Update staff status information"},
		{Name: "Delete Staff Statuses", Resource: "staff_statuses", Action: "delete", Description: "Delete staff status information"},

		{Name: "Create Baggages", Resource: "baggages", Action: "create", Description: "Create new baggages"},
		{Name: "Read Baggages", Resource: "baggages", Action: "read", Description: "View baggages information"},
		{Name: "Update Baggages", Resource: "baggages", Action: "update", Description: "Update baggages information"},
		{Name: "Delete Baggages", Resource: "baggages", Action: "delete", Description: "Delete baggages"},

		// --- Baggage Types ---
		{Name: "Create Baggage Types", Resource: "baggage_types", Action: "create", Description: "Create baggage types"},
		{Name: "Read Baggage Types", Resource: "baggage_types", Action: "read", Description: "View baggage type information"},
		{Name: "Update Baggage Types", Resource: "baggage_types", Action: "update", Description: "Update baggage type information"},
		{Name: "Delete Baggage Types", Resource: "baggage_types", Action: "delete", Description: "Delete baggage types"},

		// --- Baggage Statuses ---
		{Name: "Create Baggage Statuses", Resource: "baggage_statuses", Action: "create", Description: "Create baggage statuses"},
		{Name: "Read Baggage Statuses", Resource: "baggage_statuses", Action: "read", Description: "View baggage status information"},
		{Name: "Update Baggage Statuses", Resource: "baggage_statuses", Action: "update", Description: "Update baggage status information"},
		{Name: "Delete Baggage Statuses", Resource: "baggage_statuses", Action: "delete", Description: "Delete baggage statuses"},

		{Name: "Create Vehicle Types", Resource: "vehicle_types", Action: "create", Description: "Create new vehicle types"},
		{Name: "Read Vehicle Types", Resource: "vehicle_types", Action: "read", Description: "View vehicle type information"},
		{Name: "Update Vehicle Types", Resource: "vehicle_types", Action: "update", Description: "Update vehicle type information"},
		{Name: "Delete Vehicle Types", Resource: "vehicle_types", Action: "delete", Description: "Delete vehicle types"},

		{Name: "Create Vehicle Statuses", Resource: "vehicle_statuses", Action: "create", Description: "Create new vehicle statuses"},
		{Name: "Read Vehicle Statuses", Resource: "vehicle_statuses", Action: "read", Description: "View vehicle status information"},
		{Name: "Update Vehicle Statuses", Resource: "vehicle_statuses", Action: "update", Description: "Update vehicle status information"},
		{Name: "Delete Vehicle Statuses", Resource: "vehicle_statuses", Action: "delete", Description: "Delete vehicle statuses"},

		{Name: "Create Vehicles", Resource: "vehicles", Action: "create", Description: "Create new vehicles"},
		{Name: "Read Vehicles", Resource: "vehicles", Action: "read", Description: "View vehicle information"},
		{Name: "Update Vehicles", Resource: "vehicles", Action: "update", Description: "Update vehicle information"},
		{Name: "Delete Vehicles", Resource: "vehicles", Action: "delete", Description: "Delete vehicles"},

		{Name: "Create Stations", Resource: "stations", Action: "create", Description: "Create new stations"},
		{Name: "Read Stations", Resource: "stations", Action: "read", Description: "View station information"},
		{Name: "Update Stations", Resource: "stations", Action: "update", Description: "Update station information"},
		{Name: "Delete Stations", Resource: "stations", Action: "delete", Description: "Delete stations"},

		{Name: "Create Routes", Resource: "routes", Action: "create", Description: "Create new routes"},
		{Name: "Read Routes", Resource: "routes", Action: "read", Description: "View route information"},
		{Name: "Update Routes", Resource: "routes", Action: "update", Description: "Update route information"},
		{Name: "Delete Routes", Resource: "routes", Action: "delete", Description: "Delete routes"},

		{Name: "Create Trips", Resource: "trips", Action: "create", Description: "Create trips"},
		{Name: "Read Trips", Resource: "trips", Action: "read", Description: "View trips"},
		{Name: "Update Trips", Resource: "trips", Action: "update", Description: "Update trips"},
		{Name: "Delete Trips", Resource: "trips", Action: "delete", Description: "Delete trips"},

		{Name: "Create Seats", Resource: "seats", Action: "create", Description: "Create seats"},
		{Name: "Read Seats", Resource: "seats", Action: "read", Description: "View seats"},
		{Name: "Update Seats", Resource: "seats", Action: "update", Description: "Update seats"},
		{Name: "Delete Seats", Resource: "seats", Action: "delete", Description: "Delete seats"},

		{Name: "Create Promotions", Resource: "promotions", Action: "create", Description: "Create promotions"},
		{Name: "Read Promotions", Resource: "promotions", Action: "read", Description: "Read promotions"},
		{Name: "Update Promotions", Resource: "promotions", Action: "update", Description: "Update promotions"},
		{Name: "Delete Promotions", Resource: "promotions", Action: "delete", Description: "Delete promotions"},

		{Name: "Create Payments", Resource: "payments", Action: "create", Description: "Create payments"},
		{Name: "Read Payments", Resource: "payments", Action: "read", Description: "Read payments"},
		{Name: "Update Payments", Resource: "payments", Action: "update", Description: "Update payments"},
		{Name: "Delete Payments", Resource: "payments", Action: "delete", Description: "Delete payments"},

		{Name: "Create Bookings", Resource: "bookings", Action: "create", Description: "Create bookings"},
		{Name: "Read Bookings", Resource: "bookings", Action: "read", Description: "Read bookings"},
		{Name: "Update Bookings", Resource: "bookings", Action: "update", Description: "Update bookings"},
		{Name: "Delete Bookings", Resource: "bookings", Action: "delete", Description: "Delete bookings"},

		{Name: "Create BookingSeats", Resource: "booking_seats", Action: "create", Description: "Create booking seats"},
		{Name: "Read BookingSeats", Resource: "booking_seats", Action: "read", Description: "Read booking seats"},
		{Name: "Update BookingSeats", Resource: "booking_seats", Action: "update", Description: "Update booking seats"},
		{Name: "Delete BookingSeats", Resource: "booking_seats", Action: "delete", Description: "Delete booking seats"},

		{Name: "Create FeedBacks", Resource: "feedbacks", Action: "create", Description: "Create feedbacks"},
		{Name: "Read FeedBacks", Resource: "feedbacks", Action: "read", Description: "Read feedbacks"},
		{Name: "Update FeedBacks", Resource: "feedbacks", Action: "update", Description: "Update feedbacks"},
		{Name: "Delete FeedBacks", Resource: "feedbacks", Action: "delete", Description: "Delete feedbacks"},

		{Name: "Create Feedback Types", Resource: "feedback_types", Action: "create", Description: "Create feedback types"},
		{Name: "Read Feedback Types", Resource: "feedback_types", Action: "read", Description: "Read feedback types"},
		{Name: "Update Feedback Types", Resource: "feedback_types", Action: "update", Description: "Update feedback types"},
		{Name: "Delete Feedback Types", Resource: "feedback_types", Action: "delete", Description: "Delete feedback types"},

		{Name: "Create Feedback Statuses", Resource: "feedback_statuses", Action: "create", Description: "Create feedback statuses"},
		{Name: "Read Feedback Statuses", Resource: "feedback_statuses", Action: "read", Description: "Read feedback statuses"},
		{Name: "Update Feedback Statuses", Resource: "feedback_statuses", Action: "update", Description: "Update feedback statuses"},
		{Name: "Delete Feedback Statuses", Resource: "feedback_statuses", Action: "delete", Description: "Delete feedback statuses"},
	}
	for _, p := range perms {
		var exist models.Permission
		err := db.Where("resource = ? AND action = ?", p.Resource, p.Action).First(&exist).Error
		switch {
		case err == nil:
			// already exists
		case errors.Is(err, gorm.ErrRecordNotFound):
			if err := db.Create(&p).Error; err != nil {
				return err
			}
			log.Printf("Created permission: %s", p.Name)
		default:
			return err
		}
	}

	// 2) Ensure roles exist + attach desired permissions (idempotent)
	type roleSeed struct {
		Name        string
		Description string
		Permissions []string // "resource:action"
	}
	roles := []roleSeed{
		{
			Name:        "admin",
			Description: "System administrator with full access",
			Permissions: []string{
				"users:create", "users:read", "users:update", "users:delete",
				"passengers:create", "passengers:read", "passengers:update", "passengers:delete",
				"passenger_statuses:create", "passenger_statuses:read", "passenger_statuses:update", "passenger_statuses:delete",

				"staffs:create", "staffs:read", "staffs:update", "staffs:delete",
				"staff_statuses:create", "staff_statuses:read", "staff_statuses:update", "staff_statuses:delete",
				"baggages:create", "baggages:read", "baggages:update", "baggages:delete",
				"baggage_types:create", "baggage_types:read", "baggage_types:update", "baggage_types:delete",
				"baggage_statuses:create", "baggage_statuses:read", "baggage_statuses:update", "baggage_statuses:delete",

				"vehicle_types:create", "vehicle_types:read", "vehicle_types:update", "vehicle_types:delete",
				"vehicle_statuses:create", "vehicle_statuses:read", "vehicle_statuses:update", "vehicle_statuses:delete",
				"vehicles:create", "vehicles:read", "vehicles:update", "vehicles:delete",
				"stations:create", "stations:read", "stations:update", "stations:delete",
				"routes:create", "routes:read", "routes:update", "routes:delete",
				"trips:create", "trips:read", "trips:update", "trips:delete",
				"seats:create", "seats:read", "seats:update", "seats:delete",

				"promotions:create", "promotions:read", "promotions:update", "promotions:delete",
				"payments:create", "payments:read", "payments:update", "payments:delete",

				"bookings:create", "bookings:read", "bookings:update", "bookings:delete",
				"booking_seats:create", "booking_seats:read", "booking_seats:update", "booking_seats:delete",
				"feedbacks:create", "feedbacks:read", "feedbacks:update", "feedbacks:delete",
				"feedback_types:create", "feedback_types:read", "feedback_types:update", "feedback_types:delete",
				"feedback_statuses:create", "feedback_statuses:read", "feedback_statuses:update", "feedback_statuses:delete",
			},
		},
		{
			Name:        "user",
			Description: "Regular user with basic permissions",
			Permissions: []string{
				"users:read",
				"bookings:create", "bookings:read",
				"booking_seats:create", "booking_seats:read",
				"payments:create", "payments:read",
				"feedbacks:create", "feedbacks:read",
			},
		},
		{
			Name:        "staff",
			Description: "Staff member who can manage trips, vehicles, and passengers",
			Permissions: []string{
				"passengers:read", "passengers:update",
				"baggages:create", "baggages:read", "baggages:update",
				"vehicles:read", "vehicles:update",
				"trips:create", "trips:read", "trips:update",
				"seats:read", "seats:update",
			},
		},
		{
			Name:        "manager",
			Description: "Station or route manager overseeing operations",
			Permissions: []string{
				"staffs:read", "staffs:update",
				"vehicles:create", "vehicles:read", "vehicles:update",
				"stations:create", "stations:read", "stations:update",
				"routes:create", "routes:read", "routes:update",
				"trips:create", "trips:read", "trips:update",
				"bookings:read",
				"feedbacks:read",
			},
		},
		{
			Name:        "accountant",
			Description: "Handles financial transactions and promotions",
			Permissions: []string{
				"payments:create", "payments:read", "payments:update",
				"promotions:create", "promotions:read", "promotions:update",
				"bookings:read",
				"feedbacks:read",
			},
		},
		{
			Name:        "support",
			Description: "Customer support agent handling feedback and bookings",
			Permissions: []string{
				"bookings:read", "bookings:update",
				"booking_seats:read", "booking_seats:update",
				"feedbacks:read", "feedbacks:update",
				"feedback_types:read",
				"users:read",
			},
		},
	}

	for _, rd := range roles {
		var role models.Role
		if err := db.Where("name = ?", rd.Name).First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				role = models.Role{Name: rd.Name, Description: rd.Description}
				if err := db.Create(&role).Error; err != nil {
					return err
				}
				log.Printf("Created role: %s", role.Name)
			} else {
				return err
			}
		}

		// collect desired permissions
		rolePerms := make([]models.Permission, 0, len(rd.Permissions))
		for _, pair := range rd.Permissions {
			resource, action, ok := strings.Cut(pair, ":")
			if !ok {
				continue
			}
			var perm models.Permission
			if err := db.Where("resource = ? AND action = ?", resource, action).First(&perm).Error; err == nil {
				rolePerms = append(rolePerms, perm)
			}
		}

		// attach missing permissions (Append เป็น idempotent ถ้า unique ใน pivot)
		if len(rolePerms) > 0 {
			if err := db.Model(&role).Association("Permissions").Append(rolePerms); err != nil {
				return err
			}
			log.Printf("Ensured role %s has %d permissions", role.Name, len(rolePerms))
		}
	}

	return nil
}

func seedUser(db *gorm.DB, email, password, roleName string) error {
	// find role
	var role models.Role
	if err := db.Where("name = ?", roleName).First(&role).Error; err != nil {
		return fmt.Errorf("role %s does not exist: %w", roleName, err)
	}

	// find user by email
	var user models.User
	err := db.Where("email = ?", email).First(&user).Error

	switch {
	case err == nil:
		// user already exists → ensure they have the role
		var roles []models.Role
		if err := db.Model(&user).Association("Roles").Find(&roles); err != nil {
			return err
		}
		hasRole := false
		for _, r := range roles {
			if r.ID == role.ID {
				hasRole = true
				break
			}
		}
		if !hasRole {
			if err := db.Model(&user).Association("Roles").Append(&role); err != nil {
				return err
			}
			log.Printf("Attached role %s to existing user %s", roleName, email)
		}
		return nil

	case errors.Is(err, gorm.ErrRecordNotFound):
		// user does not exist → create
		hashed, e := utils.HashPassword(password)
		if e != nil {
			return e
		}
		user = models.User{
			Email:        email,
			PasswordHash: hashed,
			Roles:        []models.Role{role},
		}
		if e := db.Create(&user).Error; e != nil {
			return e
		}
		log.Printf("Created user %s with role %s", email, roleName)
		return nil

	default:
		return err
	}
}

func seedUsers(db *gorm.DB) error {
	users := []struct {
		Email    string
		Password string
		Role     string
	}{
		{"admin@host.local", "admin1234", "admin"},
		{"manager@host.local", "manager1234", "manager"},
		{"staff@host.local", "staff1234", "staff"},
		{"accountant@host.local", "accountant1234", "accountant"},
		{"support@host.local", "support1234", "support"},
		{"user@host.local", "user1234", "user"},
	}

	for _, u := range users {
		if err := seedUser(db, u.Email, u.Password, u.Role); err != nil {
			return err
		}
	}
	return nil
}

func seedPassengers(db *gorm.DB) error {
	statuses := []models.PassengerStatus{
		{Name: "Normal"},
		{Name: "Blacklist"},
	}

	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&statuses).Error; err != nil {
		return err
	}
	passengers := []models.Passenger{
		{
			Name:      "Somchai Prasert",
			Phone:     "0812345678",
			CitizenID: "1101700234561",
			StatusID:  statuses[0].ID,
		},
		{
			Name:      "Somsri Wattanaporn",
			Phone:     "0898765432",
			CitizenID: "3102201456782",
			StatusID:  statuses[0].ID,
		},
		{
			Name:      "Anucha Kittisak",
			Phone:     "0861122334",
			CitizenID: "1103702567893",
			StatusID:  statuses[0].ID,
		},
		{
			Name:      "Nattaporn Chaiyasit",
			Phone:     "0823344556",
			CitizenID: "3104703678904",
			StatusID:  statuses[0].ID,
		},
		{
			Name:      "Patchara Wongchai",
			Phone:     "0894455667",
			CitizenID: "1105804789015",
			StatusID:  statuses[0].ID,
		},
	}

	for _, p := range passengers {
		var existing models.Passenger
		if err := db.Where("citizen_id = ?", p.CitizenID).First(&existing).Error; err == nil {
			log.Printf("Passenger %s already exists, skipping", p.Name)
			continue
		}
		if err := db.Create(&p).Error; err != nil {
			return err
		}
		log.Printf("Seeded passenger: %s", p.Name)
	}
	return nil
}

func seedSeatsForVehicle(db *gorm.DB, vehicleID uint) error {
	seatCodes := []string{
		"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8",
		"B1", "B2", "B3", "B4", "B5", "B6", "B7", "B8",
		"C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8", "C9", "C10", "C11",
		"D1", "D2", "D3", "D4", "D5", "D6", "D7", "D8", "D9", "D10", "D11",
	}

	for _, code := range seatCodes {
		seat := models.Seat{
			Name:      code,
			VehicleID: vehicleID,
		}
		// ใช้ OnConflict เพื่อกัน insert ซ้ำ
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&seat).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedTransportData(db *gorm.DB) error {
	//helpers
	findStationID := func(name, province string) uint {
		var s models.Station
		_ = db.Where("name = ? AND province = ?", name, province).First(&s).Error
		return s.ID
	}
	findVehicleTypeID := func(typeName string) uint {
		var t models.VehicleType
		_ = db.Where("name = ?", typeName).First(&t).Error
		return t.ID
	}
	findVehicleStatusID := func(statusName string) uint {
		var s models.VehicleStatus
		_ = db.Where("name = ?", statusName).First(&s).Error
		return s.ID
	}
	findVehicleID := func(plate string) uint {
		var v models.Vehicle
		_ = db.Where("license_plate = ?", plate).First(&v).Error
		return v.ID
	}
	findRouteID := func(oName, oProv, dName, dProv string) uint {
		var r models.Route
		_ = db.Where(
			"origin_id = ? AND destination_id = ?",
			findStationID(oName, oProv),
			findStationID(dName, dProv),
		).First(&r).Error
		return r.ID
	}
	findStaffID := func(code string) uint {
		var s models.Staff
		_ = db.Where("code = ?", code).First(&s).Error
		return s.ID
	}

	// VehicleType
	vtypes := []models.VehicleType{
		{Name: "Coach"},
		{Name: "Mini Bus"},
		{Name: "VIP Sleeper"},
		{Name: "Double-Decker"},
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&vtypes).Error; err != nil {
		return err
	}

	// VehicleStatus
	vstats := []models.VehicleStatus{
		{Name: "Available"},
		{Name: "In Service"},
		{Name: "Under Maintenance"},
		{Name: "Out of Service"},
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&vstats).Error; err != nil {
		return err
	}

	// Station
	stations := []models.Station{
		{Name: "Bangkok (Mo Chit)", Province: "Bangkok"},
		{Name: "Ayutthaya", Province: "Ayutthaya"},
		{Name: "Nakhon Ratchasima", Province: "Nakhon Ratchasima"},
		{Name: "Chiang Mai", Province: "Chiang Mai"},
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&stations).Error; err != nil {
		return err
	}

	// Route
	type routeSeed struct {
		OName, OProv string
		DName, DProv string
		Dist, Dur    float64
	}
	routes := []routeSeed{
		{"Bangkok (Mo Chit)", "Bangkok", "Ayutthaya", "Ayutthaya", 76, 1.5},
		{"Bangkok (Mo Chit)", "Bangkok", "Nakhon Ratchasima", "Nakhon Ratchasima", 259, 4.0},
		{"Bangkok (Mo Chit)", "Bangkok", "Chiang Mai", "Chiang Mai", 700, 9.0},
		{"Chiang Mai", "Chiang Mai", "Bangkok (Mo Chit)", "Bangkok", 700, 9.0},
	}
	for _, r := range routes {
		oID := findStationID(r.OName, r.OProv)
		dID := findStationID(r.DName, r.DProv)

		var route models.Route
		if err := db.
			Where("origin_id = ? AND destination_id = ?", oID, dID).
			Attrs(models.Route{
				OriginID:      oID,
				DestinationID: dID,
				DistanceKM:    r.Dist,
				DurationHours: r.Dur,
			}).
			FirstOrCreate(&route).Error; err != nil {
			return err
		}
	}

	// Vehicle
	vehicles := []struct {
		Plate, Model, TypeName, StatusName string
	}{
		{"1กข-1234", "Hyundai Universe", "Coach", "Available"},
		{"1กข-5678", "Hino Liesse II", "Mini Bus", "Available"},
		{"2ขค-2222", "Scania K410", "VIP Sleeper", "Available"},
		{"3งจ-9009", "Volvo B11R Double", "Double-Decker", "Available"},
	}
	for _, v := range vehicles {
		var veh models.Vehicle
		if err := db.
			Where("license_plate = ?", v.Plate).
			Attrs(models.Vehicle{
				LicensePlate: v.Plate,
				Model:        v.Model,
				TypeID:       findVehicleTypeID(v.TypeName),
				StatusID:     findVehicleStatusID(v.StatusName),
			}).
			FirstOrCreate(&veh).Error; err != nil {
			return err
		}
		if err := seedSeatsForVehicle(db, veh.ID); err != nil {
			return err
		}
	}

	// Trip
	loc, _ := time.LoadLocation("Asia/Bangkok")
	now := time.Now().In(loc).Truncate(time.Minute)

	trips := []struct {
		OName, OProv string
		DName, DProv string
		Plate        string
		DepartIn     time.Duration
		Price        float64
		Seats        int
	}{
		{"Bangkok (Mo Chit)", "Bangkok", "Ayutthaya", "Ayutthaya", "1กข-1234", 2 * time.Hour, 150, 38},
		{"Bangkok (Mo Chit)", "Bangkok", "Nakhon Ratchasima", "Nakhon Ratchasima", "1กข-5678", 4 * time.Hour, 280, 38},
		{"Bangkok (Mo Chit)", "Bangkok", "Chiang Mai", "Chiang Mai", "2ขค-2222", 6 * time.Hour, 650, 38},
		{"Chiang Mai", "Chiang Mai", "Bangkok (Mo Chit)", "Bangkok", "2ขค-2222", 30 * time.Hour, 650, 38},
	}

	for _, t := range trips {
		depart := now.Add(t.DepartIn)

		var trip models.Trip
		if err := db.
			Where("route_id = ? AND vehicle_id = ? AND departure_timestamp = ?",
				findRouteID(t.OName, t.OProv, t.DName, t.DProv),
				findVehicleID(t.Plate),
				depart,
			).
			Attrs(models.Trip{
				RouteID:            findRouteID(t.OName, t.OProv, t.DName, t.DProv),
				VehicleID:          findVehicleID(t.Plate),
				DepartureTimestamp: depart,
				BasePrice:          t.Price,
				SeatCount:          t.Seats,
			}).
			FirstOrCreate(&trip).Error; err != nil {
			return err
		}
	}

	// Staff Status
	staffStatus := models.StaffStatus{
		Status: "active",
	}
	if err := db.Create(&staffStatus).Error; err != nil {
		return err
	}

	if err := db.Create(&models.StaffStatus{Status: "take-leave"}).Error; err != nil {
		return err
	}

	// Staff
	staffs := []models.Staff{
		{Code: "DRV001", Name: "Somchai Prasert", Phone: "081-000-0001", Email: "somchai@example.com", Position: "driver", Salary: 10000, StatusID: staffStatus.ID},
		{Code: "DRV002", Name: "Arthit K.", Phone: "081-000-0002", Email: "arthit@example.com", Position: "driver", Salary: 10000, StatusID: staffStatus.ID},
		{Code: "ATD001", Name: "Suda Chan", Phone: "081-000-0101", Email: "suda@example.com", Position: "attendant", Salary: 10000, StatusID: staffStatus.ID},
		{Code: "ATD002", Name: "Nattaya M.", Phone: "081-000-0102", Email: "nattaya@example.com", Position: "attendant", Salary: 10000, StatusID: staffStatus.ID},
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&staffs).Error; err != nil {
		return err
	}
	//BaggageType
	btypes := []models.BaggageType{
		{BaggageTypeId: "BT001", Type: "SuitCase"},
		{BaggageTypeId: "BT002", Type: "BackPack"},
		{BaggageTypeId: "BT003", Type: "Box"},
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&btypes).Error; err != nil {
		return err
	}

	//BaggageStatus
	bstats := []models.BaggageStatus{
		{BaggageStatusId: "BS001", Status: "Ready"},
		{BaggageStatusId: "BS002", Status: "Checked-in"},
		{BaggageStatusId: "BS003", Status: "Loaded"},
		{BaggageStatusId: "BS004", Status: "Delayed"},
		{BaggageStatusId: "BS005", Status: "Lost"},
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&bstats).Error; err != nil {
		return err
	}

	// TripStaff
	var allTrips []models.Trip
	if err := db.Find(&allTrips).Error; err != nil {
		return err
	}

	for i, t := range allTrips {
		driver := "DRV001"
		attendant := "ATD001"
		if i%2 == 1 {
			driver = "DRV002"
			attendant = "ATD002"
		}

		links := []models.TripStaff{
			{TripID: t.ID, StaffID: findStaffID(driver), Role: models.StaffRoleDriver, Order: 1},
			{TripID: t.ID, StaffID: findStaffID(attendant), Role: models.StaffRoleAttendant, Order: 1},
		}
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&links).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedPromotionData(db *gorm.DB) error {
	loc, _ := time.LoadLocation("Asia/Bangkok")
	now := time.Now().In(loc).Truncate(time.Minute)

	start := now.AddDate(0, 0, -7)
	end := now.AddDate(0, 1, 0)

	promos := []models.Promotion{
		{
			Name:          "WELCOME 50 THB",
			PromotionCode: "WELCOME50",
			Description:   "Fixed ฿50 off any fare",
			DiscountType:  "fixed",
			DiscountValue: 50,
			StartsAt:      &start,
			EndsAt:        &end,
			IsActive:      true,
		},
		{
			Name:          "SEPTEMBER 25% OFF",
			PromotionCode: "SEPT25",
			Description:   "25% off base fare",
			DiscountType:  "percent",
			DiscountValue: 25,
			StartsAt:      &start,
			EndsAt:        &end,
			IsActive:      true,
		},
	}

	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "promotion_code"}},
		DoNothing: true,
	}).Create(&promos).Error
}

func seedFeedbackTypesData(db *gorm.DB) error {
	types := []models.FeedbackType{
		{Name: "พนักงาน"},
		{Name: "รถ"},
		{Name: "การบริการ"},
		{Name: "การบำรุงรักษา"},
		{Name: "ความปลอดภัย"},
		{Name: "ระบบ"},
		{Name: "อื่นๆ"},
	}

	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}}, // อ้างอิง unique ที่ฟิลด์ name
		DoNothing: true,
	}).Create(&types).Error
}

func seedFeedbackStatusesData(db *gorm.DB) error {
	types := []models.FeedbackStatus{
		{Name: "ใหม่"},
		{Name: "กำลังดำเนินการ"},
		{Name: "เสร็จสิ้น"},
		{Name: "ยกเลิก"},
	}

	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}}, // อ้างอิง unique ที่ฟิลด์ name
		DoNothing: true,
	}).Create(&types).Error
}

func setInitialCurrentStation(db *gorm.DB) error {
	// โหลดรถทุกคัน
	var vehicles []models.Vehicle
	if err := db.Find(&vehicles).Error; err != nil {
		return err
	}

	for _, v := range vehicles {
		// ข้ามถ้าตั้งค่าแล้ว
		if v.CurrentStationID != nil {
			continue
		}

		// หา ทริปแรกสุดของรถ
		var firstTrip models.Trip
		err := db.
			Preload("Route").
			Where("vehicle_id = ?", v.ID).
			Order("departure_timestamp ASC").
			First(&firstTrip).Error

		if err == nil && firstTrip.ID != 0 && firstTrip.Route.ID != 0 {
			// ตั้ง current_station_id = ต้นทางของทริปแรกสุด
			if uerr := db.Model(&models.Vehicle{}).
				Where("id = ?", v.ID).
				Update("current_station_id", firstTrip.Route.OriginID).Error; uerr != nil {
				return uerr
			}
			continue
		}

		// กรณีรถคันนี้ "ยังไม่มีทริปใดๆ" ให้ fallback เป็นสถานีแรกในระบบ
		var st models.Station
		if ferr := db.Order("id ASC").First(&st).Error; ferr == nil && st.ID != 0 {
			if uerr := db.Model(&models.Vehicle{}).
				Where("id = ?", v.ID).
				Update("current_station_id", st.ID).Error; uerr != nil {
				return uerr
			}
		} else {
			// ไม่มีสถานีเลย? log ไว้เฉยๆ ไม่ให้พัง seeding
			log.Printf("[seed] warn: vehicle id=%d has no trips and no stations exist; current_station_id left NULL", v.ID)
		}
	}

	return nil
}
