package services

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

var (
	ErrTripPastTime                = errors.New("departure time must be in the future")
	ErrTripSeatCount               = errors.New("seat_count must be greater than 0")
	ErrTripBasePrice               = errors.New("base_price must be >= 0")
	ErrTripOverlap                 = errors.New("vehicle has conflicting trips in the given time window")
	ErrVehicleCurrentStationUnset  = errors.New("vehicle current station is not set")
	ErrVehicleOriginMismatch       = errors.New("trip route origin does not match vehicle current station")
	ErrTripInvalidStatusTransition = errors.New("invalid trip status transition")
	ErrNoFieldsToUpdate            = errors.New("no fields to update")
	ErrTripUpdateNotAllowed        = errors.New("cannot update a trip that is not in scheduled status")
)

type TripService struct {
	repo            *repositories.TripRepository
	routeRepo       *repositories.RouteRepository
	vehicleRepo     *repositories.VehicleRepository
	seatRepo        *repositories.SeatRepository
	bookingSeatRepo *repositories.BookingSeatRepository
	tsRepo          *repositories.TripStaffRepository
	db              *gorm.DB
}

func NewTripService(
	db *gorm.DB,
	repo *repositories.TripRepository,
	routeRepo *repositories.RouteRepository,
	vehicleRepo *repositories.VehicleRepository,
	tsRepo *repositories.TripStaffRepository,
	seatRepo *repositories.SeatRepository,
	bookingSeatRepo *repositories.BookingSeatRepository,
) *TripService {
	return &TripService{
		db:              db,
		repo:            repo,
		routeRepo:       routeRepo,
		vehicleRepo:     vehicleRepo,
		tsRepo:          tsRepo,
		seatRepo:        seatRepo,
		bookingSeatRepo: bookingSeatRepo,
	}
}

const (
	TripStatusScheduled  = "scheduled"
	TripStatusInProgress = "in_progress"
	TripStatusCompleted  = "completed"
	TripStatusCanceled   = "canceled"
)

type CreateTripParam struct {
	RouteID            uint
	VehicleID          uint
	DepartureTimestamp time.Time
	BasePrice          float64
	SeatCount          int

	DriverIDs   []uint
	AttendantID *uint
}

type UpdateTripParam struct {
	RouteID            *uint
	VehicleID          *uint
	DepartureTimestamp *time.Time
	BasePrice          *float64
	SeatCount          *int
}

func (s *TripService) validateStaffForTrip(driverIDs []uint, attendantID *uint) error {
	if len(driverIDs) > 2 {
		return errors.New("a trip can have at most 2 drivers")
	}
	if len(driverIDs) > 0 {
		var c int64
		if err := s.db.Model(&models.Staff{}).
			Where("id IN ? AND position = ?", driverIDs, models.StaffRoleDriver).
			Count(&c).Error; err != nil {
			return err
		}
		if int(c) != len(driverIDs) {
			return errors.New("some staff in driver_ids are not drivers")
		}
	}
	if attendantID != nil {
		var c int64
		if err := s.db.Model(&models.Staff{}).
			Where("id = ? AND position = ?", *attendantID, models.StaffRoleAttendant).
			Count(&c).Error; err != nil {
			return err
		}
		if c == 0 {
			return errors.New("attendant_id is not a valid attendant")
		}
	}
	return nil
}

func (s *TripService) validateCreate(p CreateTripParam) error {
	overlap, err := s.checkVehicleOverlap(p.VehicleID, p.DepartureTimestamp, p.RouteID, nil)
	if err != nil {
		return err
	}
	if overlap {
		return ErrTripOverlap
	}
	if p.SeatCount <= 0 {
		return ErrTripSeatCount
	}
	if p.BasePrice < 0 {
		return ErrTripBasePrice
	}
	// ต้องเป็นอนาคต
	if p.DepartureTimestamp.Before(time.Now().Add(-1 * time.Minute)) {
		return ErrTripPastTime
	}
	// FK
	if _, err := s.routeRepo.GetByID(p.RouteID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("route not found")
		}
		return err
	}
	if _, err := s.vehicleRepo.GetByID(p.VehicleID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("vehicle not found")
		}
		return err
	}
	if err := s.ensureVehicleAtRouteOrigin(p.VehicleID, p.RouteID); err != nil {
		return err
	}
	return nil
}

func (s *TripService) validateUpdate(orig *models.Trip, p UpdateTripParam) error {
	routeID := orig.RouteID
	if p.RouteID != nil {
		routeID = *p.RouteID
	}

	vehicleID := orig.VehicleID
	if p.VehicleID != nil {
		vehicleID = *p.VehicleID
	}

	departAt := orig.DepartureTimestamp
	if p.DepartureTimestamp != nil {
		departAt = *p.DepartureTimestamp
	}

	basePrice := orig.BasePrice
	if p.BasePrice != nil {
		basePrice = *p.BasePrice
	}

	seatCount := orig.SeatCount
	if p.SeatCount != nil {
		seatCount = *p.SeatCount
	}

	if seatCount <= 0 {
		return ErrTripSeatCount
	}
	if basePrice < 0 {
		return ErrTripBasePrice
	}
	if departAt.Before(time.Now().Add(-1 * time.Minute)) {
		return ErrTripPastTime
	}

	if _, err := s.routeRepo.GetByID(routeID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("route not found")
		}
		return err
	}
	if _, err := s.vehicleRepo.GetByID(vehicleID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("vehicle not found")
		}
		return err
	}

	return nil
}

func (s *TripService) CreateTrip(p CreateTripParam) (*models.Trip, error) {
	if err := s.validateCreate(p); err != nil {
		return nil, err
	}
	if len(p.DriverIDs) == 0 {
		return nil, errors.New("at least one driver is required")
	}
	if p.AttendantID == nil {
		return nil, errors.New("attendant_id is required")
	}
	if err := s.validateStaffForTrip(p.DriverIDs, p.AttendantID); err != nil {
		return nil, err
	}
	var trip models.Trip
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// 1) สร้าง trip
		trip = models.Trip{
			RouteID:            p.RouteID,
			VehicleID:          p.VehicleID,
			DepartureTimestamp: p.DepartureTimestamp,
			BasePrice:          p.BasePrice,
			SeatCount:          p.SeatCount,
		}
		if err := tx.Create(&trip).Error; err != nil {
			return err
		}

		// 2) แทรก driver 1..N (ถ้ามี)
		if len(p.DriverIDs) > 0 {
			var rows []models.TripStaff
			for i, sid := range p.DriverIDs {
				rows = append(rows, models.TripStaff{
					TripID: trip.ID, StaffID: sid,
					Role: models.StaffRoleDriver, Order: i + 1,
				})
			}
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}

		// 3) แทรก attendant (ถ้ามี)
		if p.AttendantID != nil {
			row := models.TripStaff{
				TripID: trip.ID, StaffID: *p.AttendantID,
				Role: models.StaffRoleAttendant, Order: 1,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return &trip, nil
}

func (s *TripService) GetTrips(option *dynamicquery.QueryOption) ([]*models.Trip, int, error) {
	return s.repo.GetAll(option)
}

func (s *TripService) GetTrip(id uint) (*models.Trip, error) {
	return s.repo.GetByID(id)
}

func (s *TripService) UpdateTrip(id uint, p UpdateTripParam) (*models.Trip, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if item.Status != "" && item.Status != TripStatusScheduled {
		return nil, ErrTripUpdateNotAllowed
	}

	if p.RouteID == nil && p.VehicleID == nil && p.DepartureTimestamp == nil &&
		p.BasePrice == nil && p.SeatCount == nil {
		return nil, ErrNoFieldsToUpdate
	}

	if err := s.validateUpdate(item, p); err != nil {
		return nil, err
	}

	newRouteID := item.RouteID
	if p.RouteID != nil {
		newRouteID = *p.RouteID
	}
	newVehicleID := item.VehicleID
	if p.VehicleID != nil {
		newVehicleID = *p.VehicleID
	}
	newDeparture := item.DepartureTimestamp
	if p.DepartureTimestamp != nil {
		newDeparture = *p.DepartureTimestamp
	}

	if newRouteID != item.RouteID || newVehicleID != item.VehicleID || !newDeparture.Equal(item.DepartureTimestamp) {
		overlap, err := s.checkVehicleOverlap(newVehicleID, newDeparture, newRouteID, &id)
		if err != nil {
			return nil, err
		}
		if overlap {
			return nil, ErrTripOverlap
		}
	}

	// บังคับต้นทางต้องตรง current station ของรถ
	if err := s.ensureVehicleAtRouteOrigin(newVehicleID, newRouteID); err != nil {
		return nil, err
	}

	if p.RouteID != nil {
		item.RouteID = *p.RouteID
	}
	if p.VehicleID != nil {
		item.VehicleID = *p.VehicleID
	}
	if p.DepartureTimestamp != nil {
		item.DepartureTimestamp = *p.DepartureTimestamp
	}
	if p.BasePrice != nil {
		item.BasePrice = *p.BasePrice
	}
	if p.SeatCount != nil {
		item.SeatCount = *p.SeatCount
	}
	return s.repo.Update(item)
}

func (s *TripService) DeleteTrip(id uint) error {
	return s.repo.DeleteByID(id)
}

// [ADDED] bulk
func (s *TripService) DeleteTrips(ids []uint) (int64, error) {
	return s.repo.DeleteByIDs(ids)
}

type ReplaceTripStaffParam struct {
	TripID      uint
	DriverIDs   []uint // 0..2 คน
	AttendantID *uint  // 0..1 คน
}

func (s *TripService) ReplaceTripStaff(p ReplaceTripStaffParam) error {
	if _, err := s.repo.GetByID(p.TripID); err != nil {
		return err // เช็คว่า trip มีจริง
	}
	if len(p.DriverIDs) > 2 {
		return errors.New("a trip can have at most 2 drivers")
	}

	// validate ตำแหน่ง driver
	if len(p.DriverIDs) > 0 {
		var c int64
		if err := s.db.Model(&models.Staff{}).
			Where("id IN ? AND position = ?", p.DriverIDs, models.StaffRoleDriver).
			Count(&c).Error; err != nil {
			return err
		}
		if int(c) != len(p.DriverIDs) {
			return errors.New("some staff in driver_ids are not drivers")
		}
	}
	// validate ตำแหน่ง attendant
	if p.AttendantID != nil {
		var c int64
		if err := s.db.Model(&models.Staff{}).
			Where("id = ? AND position = ?", *p.AttendantID, models.StaffRoleAttendant).
			Count(&c).Error; err != nil {
			return err
		}
		if c == 0 {
			return errors.New("attendant_id is not a valid attendant")
		}
	}

	// ลบของเดิมบทบาทละชุด แล้วใส่ใหม่
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.tsRepo.DeleteByTripAndRole(p.TripID, models.StaffRoleDriver); err != nil {
			return err
		}
		if err := s.tsRepo.DeleteByTripAndRole(p.TripID, models.StaffRoleAttendant); err != nil {
			return err
		}

		var rows []models.TripStaff
		for i, id := range p.DriverIDs {
			rows = append(rows, models.TripStaff{
				TripID: p.TripID, StaffID: id,
				Role: models.StaffRoleDriver, Order: i + 1, // 1 หรือ 2
			})
		}
		if p.AttendantID != nil {
			rows = append(rows, models.TripStaff{
				TripID: p.TripID, StaffID: *p.AttendantID,
				Role: models.StaffRoleAttendant, Order: 1,
			})
		}

		if len(rows) > 0 {
			if err := s.tsRepo.CreateBulk(rows); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *TripService) GetTripStaff(tripID uint) ([]models.TripStaff, error) {
	return s.tsRepo.FindByTrip(tripID)
}

type SeatSlot struct {
	Type   string `json:"type"` // "space" or "seat"
	ID     uint   `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	Status string `json:"status,omitempty"`
}

type SeatRow struct {
	Row   int        `json:"row"`
	Slots []SeatSlot `json:"slots"`
}

type SeatLayout struct {
	Rows        int       `json:"rows"`
	SeatsPerRow int       `json:"seats_per_row"`
	Layout      []SeatRow `json:"layout"`
}

type SeatInfo struct {
	Name   string
	Column string
	ID     uint
	Number int
	Status string
}

func (s *TripService) GetLayout(tripID uint) (*SeatLayout, error) {
	// get the trip with vehicle information
	trip, err := s.repo.GetWithVehicle(tripID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trip: %w", err)
	}

	// get all seats for the trip's vehicle
	seats, _, err := s.seatRepo.GetAllByVehicleID(trip.VehicleID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get seats: %w", err)
	}

	// get booked seats for this specific trip
	bookedSeats, err := s.bookingSeatRepo.GetBookedSeatsForTrip(tripID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booked seats: %w", err)
	}

	// parse and organize seats
	seatInfos := parseSeatNames(seats, bookedSeats)

	// generate layout
	return generateSeatLayout(seatInfos), nil
}

// parseSeatNames converts seat names to structured information
func parseSeatNames(seats []*models.Seat, bookedSeats map[string]string) []SeatInfo {
	var seatInfos []SeatInfo

	for _, seat := range seats {
		column, row := parseSeatName(seat.Name)
		if column == "" || row == 0 {
			continue // skip invalid seat names
		}

		status := "available"
		if bookedStatus, isBooked := bookedSeats[seat.Name]; isBooked {
			status = bookedStatus
		}

		seatInfos = append(seatInfos, SeatInfo{
			Name:   seat.Name,
			Column: column,
			Number: row,
			ID:     seat.ID,
			Status: status,
		})
	}

	// sort seats by row then column
	sort.Slice(seatInfos, func(i, j int) bool {
		if seatInfos[i].Number == seatInfos[j].Number {
			return seatInfos[i].Column < seatInfos[j].Column
		}
		return seatInfos[i].Number < seatInfos[j].Number
	})

	return seatInfos
}

// / parseSeatName extracts column letter and number from seat name (e.g., "A5" -> "A", 5)
func parseSeatName(seatName string) (string, int) {
	if len(seatName) < 2 {
		return "", 0
	}

	// find where letters end and numbers begin
	var letterPart, numberPart string
	for i, char := range seatName {
		if unicode.IsLetter(char) {
			letterPart += string(char)
		} else if unicode.IsDigit(char) {
			numberPart = seatName[i:]
			break
		}
	}

	if letterPart == "" || numberPart == "" {
		return "", 0
	}

	row, err := strconv.Atoi(numberPart)
	if err != nil {
		return "", 0
	}

	return letterPart, row
}

// generateSeatLayout creates the final seat layout structure
func generateSeatLayout(seatInfos []SeatInfo) *SeatLayout {
	if len(seatInfos) == 0 {
		return &SeatLayout{
			Rows:        0,
			SeatsPerRow: 0,
			Layout:      []SeatRow{},
		}
	}

	maxRow, columns := extractLayoutDimensions(seatInfos)
	columnNames := getSortedColumnNames(columns)
	seatMap := buildSeatLookupMap(seatInfos)

	layout := buildSeatLayout(maxRow, columnNames, seatMap)

	return &SeatLayout{
		Rows:        maxRow,
		SeatsPerRow: len(columnNames),
		Layout:      layout,
	}
}

// extractLayoutDimensions determines the maximum row and available columns
func extractLayoutDimensions(seatInfos []SeatInfo) (int, map[string]bool) {
	maxRow := 0
	columns := make(map[string]bool)

	for _, seat := range seatInfos {
		if seat.Number > maxRow {
			maxRow = seat.Number
		}
		columns[seat.Column] = true
	}

	return maxRow, columns
}

// getSortedColumnNames returns alphabetically sorted column names
func getSortedColumnNames(columns map[string]bool) []string {
	var columnNames []string
	for col := range columns {
		columnNames = append(columnNames, col)
	}
	sort.Strings(columnNames)
	return columnNames
}

// buildSeatLookupMap creates a map for O(1) seat lookups by name
func buildSeatLookupMap(seatInfos []SeatInfo) map[string]SeatInfo {
	seatMap := make(map[string]SeatInfo)
	for _, seat := range seatInfos {
		seatMap[seat.Name] = seat
	}
	return seatMap
}

// buildSeatLayout constructs the complete seat layout row by row
func buildSeatLayout(maxRow int, columnNames []string, seatMap map[string]SeatInfo) []SeatRow {
	seatCounter := initializeSeatCounters(columnNames)
	spaceConfig := getSpaceConfiguration()

	var layout []SeatRow

	for row := 1; row <= maxRow; row++ {
		seatRow := createRowLayout(row, columnNames, seatCounter, seatMap, spaceConfig)
		layout = append(layout, seatRow)
	}

	return layout
}

// initializeSeatCounters sets up counters for each column starting at 1
func initializeSeatCounters(columnNames []string) map[string]int {
	counters := make(map[string]int)
	for _, col := range columnNames {
		counters[col] = 1
	}
	return counters
}

// spaceConfiguration holds the rules for where spaces should appear
type spaceConfiguration struct {
	spaceRows    map[int]bool
	spaceColumns map[string]bool
}

// getSpaceConfiguration returns the predefined space rules
func getSpaceConfiguration() spaceConfiguration {
	return spaceConfiguration{
		spaceRows:    map[int]bool{1: true, 6: true, 7: true}, // rows with spaces
		spaceColumns: map[string]bool{"A": true, "B": true},   // columns that can have spaces
	}
}

// createRowLayout builds a single row of the seat layout
func createRowLayout(row int, columnNames []string, seatCounter map[string]int, seatMap map[string]SeatInfo, config spaceConfiguration) SeatRow {
	seatRow := SeatRow{
		Row:   row,
		Slots: make([]SeatSlot, len(columnNames)),
	}

	for i, column := range columnNames {
		seatRow.Slots[i] = createSeatSlot(row, column, seatCounter, seatMap, config)
	}

	return seatRow
}

// createSeatSlot determines whether to create a space or seat slot
func createSeatSlot(row int, column string, seatCounter map[string]int, seatMap map[string]SeatInfo, config spaceConfiguration) SeatSlot {
	// check if this position should be a space
	if shouldBeSpace(row, column, config) {
		return SeatSlot{Type: "space"}
	}

	// try to find the expected seat
	expectedSeatName := fmt.Sprintf("%s%d", column, seatCounter[column])
	if seat, exists := seatMap[expectedSeatName]; exists {
		seatCounter[column]++
		return SeatSlot{
			Type:   "seat",
			Name:   seat.Name,
			ID:     seat.ID,
			Status: seat.Status,
		}
	}

	// no seat found, create a space
	return SeatSlot{Type: "space"}
}

// shouldBeSpace determines if a position should be a space based on configuration
func shouldBeSpace(row int, column string, config spaceConfiguration) bool {
	return config.spaceRows[row] && config.spaceColumns[column]
}

// checkVehicleOverlap ตรวจว่ารอบใหม่ทับกับรอบเดิมของรถหรือไม่
// ignoreTripID: กรณีอัปเดต ให้ข้ามรอบตัวเอง
func (s *TripService) checkVehicleOverlap(
	vehicleID uint,
	candidateStart time.Time,
	candidateRouteID uint,
	ignoreTripID *uint,
) (bool, error) {
	// โหลด route เพื่อรู้ระยะเวลาเดินทางของ "รอบใหม่" ที่กำลังจะสร้าง/อัปเดต
	route, err := s.routeRepo.GetByID(candidateRouteID)
	if err != nil {
		return false, err
	}
	candidateEnd := calcEndTime(candidateStart, route.DurationHours)

	// ดึงรอบทั้งหมดของรถคันนี้ (preload Route แล้ว)
	trips, err := s.repo.ListByVehicle(vehicleID)
	if err != nil {
		return false, err
	}

	for _, t := range trips {
		if ignoreTripID != nil && t.ID == *ignoreTripID {
			continue
		}
		existingStart := t.DepartureTimestamp
		existingEnd := calcEndTime(t.DepartureTimestamp, t.Route.DurationHours)

		// กฎ overlap มาตรฐาน: startA < endB && startB < endA
		if existingStart.Before(candidateEnd) && candidateStart.Before(existingEnd) {
			return true, nil
		}
	}
	return false, nil
}

func (s *TripService) ensureVehicleAtRouteOrigin(vehicleID, routeID uint) error {
	veh, err := s.vehicleRepo.GetByID(vehicleID)
	if err != nil {
		return err
	}
	rt, err := s.routeRepo.GetByID(routeID)
	if err != nil {
		return err
	}

	if veh.CurrentStationID == nil {
		return ErrVehicleCurrentStationUnset
	}
	if *veh.CurrentStationID != rt.OriginID {
		return ErrVehicleOriginMismatch
	}
	return nil
}

// helper: แปลงชั่วโมง → สิ้นสุดทริป ===
func calcEndTime(start time.Time, durationHours float64) time.Time {
	minutes := int(math.Round(durationHours * 60.0))
	return start.Add(time.Duration(minutes) * time.Minute)
}

// helper: หา vehicle_status.id ตามชื่อแบบ normalize (inservice / available) ===
func norm(s string) string {
	x := strings.ToLower(s)
	x = strings.ReplaceAll(x, " ", "")
	x = strings.ReplaceAll(x, "-", "")
	return x
}
func (s *TripService) findVehicleStatusIDByName(tx *gorm.DB, want string) (uint, error) {
	var vs models.VehicleStatus
	if err := tx.
		Where("REPLACE(REPLACE(LOWER(name),' ',''),'-','') = ?", norm(want)).
		First(&vs).Error; err != nil {
		return 0, err
	}
	return vs.ID, nil
}

// เริ่มทริป: scheduled -> in_progress + รถเป็น In Service ===
func (s *TripService) StartTrip(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// โหลดทริปพร้อม Route
		var t models.Trip
		if err := tx.Preload("Route").First(&t, id).Error; err != nil {
			return err
		}
		// ตรวจทรานซิชัน
		if t.Status != "" && t.Status != TripStatusScheduled {
			return ErrTripInvalidStatusTransition
		}

		// โหลดรถ
		var v models.Vehicle
		if err := tx.First(&v, t.VehicleID).Error; err != nil {
			return err
		}

		// Guard: รถต้องอยู่ที่ต้นทาง
		if v.CurrentStationID == nil {
			return ErrVehicleCurrentStationUnset
		}
		if *v.CurrentStationID != t.Route.OriginID {
			return ErrVehicleOriginMismatch
		}

		// เซ็ตสถานะรถ → In Service
		inServiceID, err := s.findVehicleStatusIDByName(tx, "in service")
		if err != nil {
			return err
		}
		if err := tx.Model(&models.Vehicle{}).
			Where("id = ?", v.ID).
			Update("status_id", inServiceID).Error; err != nil {
			return err
		}

		// เซ็ตสถานะทริป → in_progress
		return tx.Model(&models.Trip{}).
			Where("id = ?", t.ID).
			Update("status", TripStatusInProgress).Error
	})
}

// จบทริป: in_progress -> completed + รถย้ายสถานี + รถเป็น Available ===
// จบทริป: in_progress -> completed + รถย้ายสถานี + รถเป็น Available
func (s *TripService) CompleteTrip(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var t models.Trip
		if err := tx.Preload("Route").First(&t, id).Error; err != nil {
			return err
		}
		if t.Status != TripStatusInProgress {
			return ErrTripInvalidStatusTransition
		}
		if err := tx.Model(&models.Vehicle{}).
			Where("id = ?", t.VehicleID).
			Update("current_station_id", t.Route.DestinationID).Error; err != nil {
			return err
		}
		availableID, err := s.findVehicleStatusIDByName(tx, "available")
		if err != nil {
			return err
		}
		if err := tx.Model(&models.Vehicle{}).
			Where("id = ?", t.VehicleID).
			Update("status_id", availableID).Error; err != nil {
			return err
		}
		return tx.Model(&models.Trip{}).
			Where("id = ?", t.ID).
			Update("status", TripStatusCompleted).Error
	})
}

// === ยกเลิกทริป: scheduled -> canceled (ไม่แตะรถ) ===
func (s *TripService) CancelTrip(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var t models.Trip
		if err := tx.First(&t, id).Error; err != nil {
			return err
		}
		if t.Status != "" && t.Status != TripStatusScheduled {
			return ErrTripInvalidStatusTransition
		}
		return tx.Model(&models.Trip{}).
			Where("id = ?", t.ID).
			Update("status", TripStatusCanceled).Error
	})
}
