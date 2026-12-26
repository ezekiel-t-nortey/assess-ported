package repositories

import (
	"assess/internal/domain"
	"database/sql"
	"fmt"
)

type SBAResultRepository struct {
	db *sql.DB
}

func NewSBAResultRepository(db *sql.DB) *SBAResultRepository {
	return &SBAResultRepository{
		db: db,
	}
}

// Save stores or updates cached SBA results.
func (r *SBAResultRepository) Save(cache domain.SBAResultCache) error {
	query := `
		INSERT INTO sba_results_cache (
			class_name,
			term,
			academic_year,
			data,
			fetched_at
		)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(class_name, term, academic_year)
		DO UPDATE SET
			data = excluded.data,
			fetched_at = excluded.fetched_at
	`

	_, err := r.db.Exec(
		query,
		cache.ClassName,
		cache.Term,
		cache.AcademicYear,
		cache.Data,
		cache.FetchedAt,
	)

	if err != nil {
		return fmt.Errorf("save SBA result cache: %w", err)
	}

	return nil
}

// Find retrieves cached SBA results.
func (r *SBAResultRepository) Find(
	className string,
	term string,
	academicYear string,
) (*domain.SBAResultCache, error) {

	query := `
		SELECT
			class_name,
			term,
			academic_year,
			data,
			fetched_at
		FROM sba_results_cache
		WHERE class_name = ?
			AND term = ?
			AND academic_year = ?
	`

	var cache domain.SBAResultCache

	err := r.db.QueryRow(
		query,
		className,
		term,
		academicYear,
	).Scan(
		&cache.ClassName,
		&cache.Term,
		&cache.AcademicYear,
		&cache.Data,
		&cache.FetchedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("find SBA result cache: %w", err)
	}

	return &cache, nil
}

// Delete removes cached SBA results for a specific class, term and year.
func (r *SBAResultRepository) Delete(
	className string,
	term string,
	academicYear string,
) error {

	query := `
		DELETE FROM sba_results_cache
		WHERE class_name = ?
			AND term = ?
			AND academic_year = ?
	`

	_, err := r.db.Exec(
		query,
		className,
		term,
		academicYear,
	)

	if err != nil {
		return fmt.Errorf("delete SBA result cache: %w", err)
	}

	return nil
}
