package services

import (
	"errors"
	"fmt"

	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/repositories"
	dynamicquery "github.com/mairuu/sa-backend/pkg/dynamic_query"
	"gorm.io/gorm"
)

var (
	ErrSameStation     = errors.New("origin_id and destination_id must be different")
	ErrInvalidDistance = errors.New("distance_km must be greater than 0")
	ErrInvalidDuration = errors.New("duration_hours must be greater than 0")
)

type RouteService struct {
	repo        *repositories.RouteRepository
	stationRepo *repositories.StationRepository
}

func NewRouteService(repo *repositories.RouteRepository, stationRepo *repositories.StationRepository) *RouteService {
	return &RouteService{repo: repo, stationRepo: stationRepo}
}

type CreateRouteParam struct {
	OriginID      uint
	DestinationID uint
	DistanceKM    float64
	DurationHours float64
}
type UpdateRouteParam struct {
	OriginID      *uint
	DestinationID *uint
	DistanceKM    *float64
	DurationHours *float64
}

func (s *RouteService) validate(p CreateRouteParam) error {
	if p.OriginID == p.DestinationID {
		return ErrSameStation
	}
	if p.DistanceKM <= 0 {
		return ErrInvalidDistance
	}
	if p.DurationHours <= 0 {
		return ErrInvalidDuration
	}
	// FK
	if _, err := s.stationRepo.GetByID(p.OriginID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("origin station not found")
		}
		return err
	}
	if _, err := s.stationRepo.GetByID(p.DestinationID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("destination station not found")
		}
		return err
	}
	return nil
}
func (s *RouteService) validateUpdate(orig *models.Route, p UpdateRouteParam) error {
	originID := orig.OriginID
	if p.OriginID != nil {
		originID = *p.OriginID
	}

	destID := orig.DestinationID
	if p.DestinationID != nil {
		destID = *p.DestinationID
	}

	distKM := orig.DistanceKM
	if p.DistanceKM != nil {
		distKM = *p.DistanceKM
	}

	durHrs := orig.DurationHours
	if p.DurationHours != nil {
		durHrs = *p.DurationHours
	}

	if originID == destID {
		return ErrSameStation
	}
	if distKM <= 0 {
		return ErrInvalidDistance
	}
	if durHrs <= 0 {
		return ErrInvalidDuration
	}

	// ตรวจ FK ด้วยค่าหลังรวม
	if _, err := s.stationRepo.GetByID(originID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("origin station not found")
		}
		return err
	}
	if _, err := s.stationRepo.GetByID(destID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("destination station not found")
		}
		return err
	}

	return nil
}

func (s *RouteService) CreateRoute(p CreateRouteParam) (*models.Route, error) {
	if err := s.validate(p); err != nil {
		return nil, err
	}
	return s.repo.Create(&models.Route{
		OriginID:      p.OriginID,
		DestinationID: p.DestinationID,
		DistanceKM:    p.DistanceKM,
		DurationHours: p.DurationHours,
	})
}

func (s *RouteService) GetRoutes(option *dynamicquery.QueryOption) ([]*models.Route, int, error) {
	return s.repo.GetAll(option)
}

func (s *RouteService) GetRoute(id uint) (*models.Route, error) {
	return s.repo.GetByID(id)
}

func (s *RouteService) UpdateRoute(id uint, p UpdateRouteParam) (*models.Route, error) {

	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if err := s.validateUpdate(item, p); err != nil {
		return nil, err
	}

	if p.OriginID != nil {
		item.OriginID = *p.OriginID
	}
	if p.DestinationID != nil {
		item.DestinationID = *p.DestinationID
	}
	if p.DistanceKM != nil {
		item.DistanceKM = *p.DistanceKM
	}
	if p.DurationHours != nil {
		item.DurationHours = *p.DurationHours
	}

	return s.repo.Update(item)
}

func (s *RouteService) DeleteRoute(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *RouteService) DeleteRoutes(ids []uint) (int64, error) {
	return s.repo.DeleteByIDs(ids)
}
