package repositories

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"assess/internal/domain"
)

type SyncQueueRepository struct {
	db *sql.DB
}

func NewSyncQueueRepository(db *sql.DB) *SyncQueueRepository {
	return &SyncQueueRepository{
		db: db,
	}
}

func (r *SyncQueueRepository) Enqueue(job domain.SyncJob, payload any) error {

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal sync payload: %w", err)
	}

	_, err = r.db.Exec(`
        INSERT INTO sync_queue
        (
            entity,
            entity_id,
            action,
            payload,
            status,
            created_at
        )
        VALUES (?, ?, ?, ?, 'pending', ?)
    `,
		job.Entity,
		job.EntityID,
		job.Action,
		string(data),
		time.Now().UTC().Format(time.RFC3339),
	)

	if err != nil {
		return fmt.Errorf("enqueue sync job: %w", err)
	}

	return nil
}

func (r *SyncQueueRepository) EnqueueTx(
	tx *sql.Tx,
	job domain.SyncJob,
	payload any,
) error {
	if tx == nil {
		return fmt.Errorf("transaction cannot be nil")
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal sync payload: %w", err)
	}

	_, err = tx.Exec(`
		INSERT INTO sync_queue (
			entity,
			entity_id,
			action,
			payload,
			status,
			created_at
		)
		VALUES (?, ?, ?, ?, 'pending', ?)
	`,
		job.Entity,
		job.EntityID,
		job.Action,
		string(data),
		time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert sync job: %w", err)
	}

	return nil
}

func (r *SyncQueueRepository) GetPending() ([]domain.SyncJob, error) {

	rows, err := r.db.Query(`
        SELECT
            id,
            entity,
            entity_id,
            action,
            payload,
            status,
            created_at
        FROM sync_queue
        WHERE status = 'pending'
        ORDER BY id ASC
    `)

	if err != nil {
		return nil, fmt.Errorf("get pending sync jobs: %w", err)
	}

	defer rows.Close()

	var jobs []domain.SyncJob

	for rows.Next() {
		var job domain.SyncJob

		if err := rows.Scan(
			&job.ID,
			&job.Entity,
			&job.EntityID,
			&job.Action,
			&job.Payload,
			&job.Status,
			&job.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan sync job: %w", err)
		}

		jobs = append(jobs, job)
	}

	return jobs, rows.Err()
}

func (r *SyncQueueRepository) MarkDone(id int64) error {

	_, err := r.db.Exec(`
        UPDATE sync_queue
        SET status = 'done'
        WHERE id = ?
    `, id)

	return err
}
