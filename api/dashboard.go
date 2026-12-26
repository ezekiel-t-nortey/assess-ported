package api

import (
	"assess/internal/domain"
	"fmt"
)

func (a *AssessAPI) GetDashboardData() (domain.DashboardData, error) {
	if a.container == nil {
		return domain.DashboardData{}, fmt.Errorf(
			"application container is not initialized",
		)
	}

	if a.container.DashboardService == nil {
		return domain.DashboardData{}, fmt.Errorf(
			"dashboard service is not initialized",
		)
	}

	return a.container.DashboardService.GetDashboardData()
}

// GetAcademicPerformance retrieves academic performance
// indicators for the current term and academic year.
func (a *AssessAPI) GetAcademicPerformance() (domain.AcademicPerformance, error) {

	if a.container == nil {
		return domain.AcademicPerformance{}, fmt.Errorf(
			"application container is not initialized",
		)
	}

	if a.container.DashboardService == nil {
		return domain.AcademicPerformance{}, fmt.Errorf(
			"dashboard service is not initialized",
		)
	}

	return a.container.DashboardService.GetAcademicPerformance()
}
