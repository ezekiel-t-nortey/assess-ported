package services

import (
	"assess/internal/domain"
	"assess/internal/repositories"
	"assess/internal/store"
	"fmt"
)

type DashboardService struct {
	dashboardRepo *repositories.DashboardRepository
	store         *store.Store
}

func NewDashboardService(
	dashboardRepo *repositories.DashboardRepository,
	appStore *store.Store,
) *DashboardService {
	return &DashboardService{
		dashboardRepo: dashboardRepo,
		store:         appStore,
	}
}

func (s *DashboardService) GetDashboardData() (domain.DashboardData, error) {
	var data domain.DashboardData

	// Get current academic settings.
	settings := s.store.GetSettings()

	data.CurrentTerm = settings.CurrentTerm
	data.CurrentAcademicYear = settings.CurrentAcademicYear

	// Get dashboard statistics from SQLite.
	stats, err := s.dashboardRepo.GetStats(
		settings.CurrentTerm,
		settings.CurrentAcademicYear,
	)
	if err != nil {
		return data, fmt.Errorf("get dashboard statistics: %w", err)
	}

	data.TotalStudents = stats.TotalStudents
	data.TotalClasses = stats.TotalClasses
	data.ActiveStudents = stats.ActiveStudents
	data.ResultsProcessed = stats.ResultsProcessed
	data.SBAProcessed = stats.SBAProcessed

	return data, nil
}

func (s *DashboardService) GetAcademicPerformance() (domain.AcademicPerformance, error) {
	if s.dashboardRepo == nil {
		return domain.AcademicPerformance{}, fmt.Errorf(
			"dashboard repository is not initialized",
		)
	}

	if s.store == nil {
		return domain.AcademicPerformance{}, fmt.Errorf(
			"application store is not initialized",
		)
	}

	settings := s.store.GetSettings()

	return s.dashboardRepo.GetAcademicPerformance(
		settings.CurrentTerm,
		settings.CurrentAcademicYear,
	)
}
