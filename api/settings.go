package api

import (
	"assess/internal/store"
	"fmt"
	"strings"
)

// SchoolInformation contains only the school details
// that should be visible and editable in Settings.
type SchoolInformation struct {
	Name           string `json:"name"`
	Address        string `json:"address"`
	LogoPath       string `json:"logoPath"`
	Email          string `json:"email"`
	PrimaryPhone   string `json:"primaryPhone"`
	SecondaryPhone string `json:"secondaryPhone"`
	Category       string `json:"category"`
	Stream         int    `json:"stream"`
}

// SchoolInformationPatch allows partial updates to school information.
// Password and IsActivated are intentionally excluded.
type SchoolInformationPatch struct {
	Name           *string `json:"name,omitempty"`
	Address        *string `json:"address,omitempty"`
	LogoPath       *string `json:"logoPath,omitempty"`
	Email          *string `json:"email,omitempty"`
	PrimaryPhone   *string `json:"primaryPhone,omitempty"`
	SecondaryPhone *string `json:"secondaryPhone,omitempty"`
	Category       *string `json:"category,omitempty"`
	Stream         *int    `json:"stream,omitempty"`
}

// GetSchoolInformation retrieves the editable school profile.
func (a *AssessAPI) GetSchoolInformation() (SchoolInformation, error) {
	if a.container == nil || a.container.Store == nil {
		return SchoolInformation{}, fmt.Errorf(
			"application store is not initialized",
		)
	}

	school := a.container.Store.GetSchool()

	return SchoolInformation{
		Name:           school.Name,
		Address:        school.Address,
		LogoPath:       school.LogoPath,
		Email:          school.Email,
		PrimaryPhone:   school.PrimaryPhone,
		SecondaryPhone: school.SecondaryPhone,
		Category:       school.Category,
		Stream:         school.Stream,
	}, nil
}

// UpdateSchoolInformation updates editable school profile fields.
func (a *AssessAPI) UpdateSchoolInformation(
	patch SchoolInformationPatch,
) error {
	if a.container == nil || a.container.Store == nil {
		return fmt.Errorf("application store is not initialized")
	}

	if patch.Name != nil && strings.TrimSpace(*patch.Name) == "" {
		return fmt.Errorf("school name is required")
	}

	if patch.Stream != nil && *patch.Stream < 0 {
		return fmt.Errorf("school stream cannot be negative")
	}

	storePatch := store.SchoolPatch{
		Name:           patch.Name,
		Address:        patch.Address,
		LogoPath:       patch.LogoPath,
		Email:          patch.Email,
		PrimaryPhone:   patch.PrimaryPhone,
		SecondaryPhone: patch.SecondaryPhone,
		Category:       patch.Category,
		Stream:         patch.Stream,
	}

	return a.container.Store.SetSchool(storePatch)
}

// UpdateAppSettings updates application settings.
func (a *AssessAPI) UpdateAppSettings(
	patch store.SettingsPatch,
) error {
	if a.container == nil || a.container.Store == nil {
		return fmt.Errorf("application store is not initialized")
	}

	if patch.CurrentTerm != nil &&
		strings.TrimSpace(*patch.CurrentTerm) == "" {
		return fmt.Errorf("current term is required")
	}

	if patch.CurrentAcademicYear != nil &&
		strings.TrimSpace(*patch.CurrentAcademicYear) == "" {
		return fmt.Errorf("current academic year is required")
	}

	if patch.TotalAttendance != nil && *patch.TotalAttendance < 0 {
		return fmt.Errorf("total attendance cannot be negative")
	}

	if patch.Tuition != nil && *patch.Tuition < 0 {
		return fmt.Errorf("tuition cannot be negative")
	}

	if patch.Feeding != nil && *patch.Feeding < 0 {
		return fmt.Errorf("feeding fee cannot be negative")
	}

	return a.container.Store.SetSettings(patch)
}

// AddAcademicYear adds a new academic year.
func (a *AssessAPI) AddAcademicYear(year string) error {
	if a.container == nil || a.container.Store == nil {
		return fmt.Errorf("application store is not initialized")
	}

	year = strings.TrimSpace(year)

	if year == "" {
		return fmt.Errorf("academic year is required")
	}

	return a.container.Store.AddAcademicYear(year)
}

// RemoveAcademicYear removes an academic year.
func (a *AssessAPI) RemoveAcademicYear(year string) error {
	if a.container == nil || a.container.Store == nil {
		return fmt.Errorf("application store is not initialized")
	}

	year = strings.TrimSpace(year)

	if year == "" {
		return fmt.Errorf("academic year is required")
	}

	currentSettings := a.container.Store.GetSettings()

	if currentSettings.CurrentAcademicYear == year {
		return fmt.Errorf(
			"you cannot remove the current academic year",
		)
	}

	return a.container.Store.RemoveAcademicYear(year)
}
