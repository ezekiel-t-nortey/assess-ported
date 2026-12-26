package services

import (
	"encoding/json"
	"fmt"
	"strings"

	"assess/internal/domain"
	"assess/internal/gateways/google"
	"assess/internal/repositories"
)

type PushService struct {
	queue   *repositories.SyncQueueRepository
	factory *google.GatewayFactory
}

func NewPushService(queue *repositories.SyncQueueRepository, factory *google.GatewayFactory) *PushService {
	return &PushService{
		queue:   queue,
		factory: factory,
	}
}

// ProcessQueue pushes all pending local changes to Google.

func (p *PushService) ProcessQueue() error {
	jobs, err := p.queue.GetPending()
	if err != nil {
		return fmt.Errorf("get pending sync jobs: %w", err)
	}

	if len(jobs) == 0 {
		return nil
	}

	// Create the student gateway only when a student job needs it.
	var studentGateway *google.StudentGateway

	getStudentGateway := func() (*google.StudentGateway, error) {
		if studentGateway != nil {
			return studentGateway, nil
		}

		gatewayValue, err := p.factory.Create("student")
		if err != nil {
			return nil, fmt.Errorf("create student gateway: %w", err)
		}

		gateway, ok := gatewayValue.(*google.StudentGateway)
		if !ok {
			return nil, fmt.Errorf(
				"invalid student gateway type %T",
				gatewayValue,
			)
		}

		studentGateway = gateway
		return studentGateway, nil
	}

	for i := 0; i < len(jobs); {
		job := jobs[i]

		// Batch consecutive student creation jobs.
		if job.Entity == "student" && job.Action == "create" {
			batch := make([]domain.SyncJob, 0)

			for i < len(jobs) &&
				jobs[i].Entity == "student" &&
				jobs[i].Action == "create" {

				batch = append(batch, jobs[i])
				i++
			}

			if err := p.processStudentBatch(
				batch,
				getStudentGateway,
			); err != nil {
				return fmt.Errorf(
					"process student creation batch: %w",
					err,
				)
			}

			continue
		}

		// Batch consecutive student deletion jobs.
		if job.Entity == "student" && job.Action == "delete" {
			batch := make([]domain.SyncJob, 0)

			for i < len(jobs) &&
				jobs[i].Entity == "student" &&
				jobs[i].Action == "delete" {

				batch = append(batch, jobs[i])
				i++
			}

			if err := p.processStudentDeleteBatch(
				batch,
				getStudentGateway,
			); err != nil {
				return fmt.Errorf(
					"process student deletion batch: %w",
					err,
				)
			}

			continue
		}

		// Handle jobs that do not belong to a batch.
		switch job.Entity {
		case "student":
			if err := p.processStudent(job); err != nil {
				return fmt.Errorf(
					"process student sync job %d: %w",
					job.ID,
					err,
				)
			}

		case "result":
			if err := p.processResult(job); err != nil {
				return fmt.Errorf(
					"process result sync job %d: %w",
					job.ID,
					err,
				)
			}

		default:
			return fmt.Errorf(
				"unsupported sync entity %q for job %d",
				job.Entity,
				job.ID,
			)
		}

		// Mark individual jobs done only after processing succeeds.
		if err := p.queue.MarkDone(job.ID); err != nil {
			return fmt.Errorf(
				"mark sync job %d as done: %w",
				job.ID,
				err,
			)
		}

		i++
	}

	return nil
}

// processStudent synchronizes one student with Google Sheets.
func (p *PushService) processStudent(job domain.SyncJob) error {
	fmt.Println("Processing student job:", job.ID)

	var student domain.Student

	if err := json.Unmarshal(
		[]byte(job.Payload),
		&student,
	); err != nil {
		return fmt.Errorf(
			"decode student payload: %w",
			err,
		)
	}

	if student.StudentID == "" {
		return fmt.Errorf(
			"student payload has empty student ID",
		)
	}

	gatewayValue, err := p.factory.Create("student")
	if err != nil {
		return fmt.Errorf(
			"create student gateway: %w",
			err,
		)
	}

	gateway, ok := gatewayValue.(*google.StudentGateway)
	if !ok {
		return fmt.Errorf(
			"invalid student gateway type %T",
			gatewayValue,
		)
	}

	switch job.Action {
	case "sync":
		fmt.Println("Syncing student:", student.StudentID)
		return p.syncStudent(gateway, student)

	case "create":
		fmt.Println("Appending student:", student.StudentID)
		return gateway.AppendStudent(student)

	case "update":
		fmt.Println("Updating student:", student.StudentID)
		return gateway.UpdateStudent(student)

	case "delete":
		fmt.Println("Deleting student:", student.StudentID)
		return gateway.DeleteStudent(student.StudentID)

	default:
		return fmt.Errorf(
			"unsupported student action %q",
			job.Action,
		)
	}
}

// processStudentBatch synchronizes a batch of student creation jobs with Google Sheets.
func (p *PushService) processStudentBatch(jobs []domain.SyncJob, getGateway func() (*google.StudentGateway, error),
) error {
	if len(jobs) == 0 {
		return nil
	}

	students := make([]domain.Student, 0, len(jobs))
	jobByStudentID := make(map[string]domain.SyncJob, len(jobs))

	// Decode the queued student payloads.
	for _, job := range jobs {
		var student domain.Student

		if err := json.Unmarshal([]byte(job.Payload), &student); err != nil {
			return fmt.Errorf(
				"decode student job %d: %w",
				job.ID,
				err,
			)
		}

		if strings.TrimSpace(student.StudentID) == "" {
			return fmt.Errorf(
				"student job %d has an empty student ID",
				job.ID,
			)
		}

		if _, exists := jobByStudentID[student.StudentID]; exists {
			return fmt.Errorf(
				"multiple create jobs for student %s in one batch",
				student.StudentID,
			)
		}

		students = append(students, student)
		jobByStudentID[student.StudentID] = job
	}

	gateway, err := getGateway()
	if err != nil {
		return fmt.Errorf("create student gateway: %w", err)
	}

	// Read the remote sheet before appending. This is what makes
	// retrying a previously successful append safe.
	remoteStudents, err := gateway.ReadStudents()
	if err != nil {
		return fmt.Errorf("read remote students before batch append: %w", err)
	}

	remoteByID := make(map[string]domain.Student, len(remoteStudents))
	for _, student := range remoteStudents {
		remoteByID[student.StudentID] = student
	}

	var studentsToAppend []domain.Student

	for _, student := range students {
		_, exists := remoteByID[student.StudentID]

		if !exists {
			studentsToAppend = append(studentsToAppend, student)
			continue
		}

		// This student was already appended, possibly by an earlier
		// attempt whose queue jobs were not marked done.
		// Update it individually rather than appending a duplicate.
		if err := gateway.UpdateStudent(student); err != nil {
			return fmt.Errorf(
				"update existing remote student %s: %w",
				student.StudentID,
				err,
			)
		}
	}

	// One Google Sheets append request for all missing students.
	if len(studentsToAppend) > 0 {
		if err := gateway.AppendStudents(studentsToAppend); err != nil {
			return fmt.Errorf(
				"append %d new students: %w",
				len(studentsToAppend),
				err,
			)
		}
	}

	// Mark jobs done only after all remote operations succeed.
	for _, job := range jobs {
		if err := p.queue.MarkDone(job.ID); err != nil {
			return fmt.Errorf(
				"remote students processed, but could not mark job %d done: %w",
				job.ID,
				err,
			)
		}
	}

	return nil
}

// processStudentDeleteBatch deletes a batch of students from Google Sheets.
func (p *PushService) processStudentDeleteBatch(
	jobs []domain.SyncJob,
	getGateway func() (*google.StudentGateway, error),
) error {
	if len(jobs) == 0 {
		return nil
	}

	gateway, err := getGateway()
	if err != nil {
		return fmt.Errorf("create student gateway: %w", err)
	}

	studentIDs := make([]string, 0, len(jobs))
	seen := make(map[string]struct{}, len(jobs))

	// Decode each queued payload and collect unique student IDs.
	for _, job := range jobs {
		var student domain.Student

		if err := json.Unmarshal(
			[]byte(job.Payload),
			&student,
		); err != nil {
			return fmt.Errorf(
				"decode student deletion job %d: %w",
				job.ID,
				err,
			)
		}

		studentID := strings.TrimSpace(student.StudentID)
		if studentID == "" {
			studentID = strings.TrimSpace(job.EntityID)
		}

		if studentID == "" {
			return fmt.Errorf(
				"student deletion job %d has an empty student ID",
				job.ID,
			)
		}

		if _, exists := seen[studentID]; exists {
			continue
		}

		seen[studentID] = struct{}{}
		studentIDs = append(studentIDs, studentID)
	}

	// Delete all collected students using one gateway batch operation.
	if err := gateway.DeleteStudents(studentIDs); err != nil {
		return fmt.Errorf(
			"delete %d students from Google Sheets: %w",
			len(studentIDs),
			err,
		)
	}

	// Mark jobs done only after the remote batch deletion succeeds.
	for _, job := range jobs {
		if err := p.queue.MarkDone(job.ID); err != nil {
			return fmt.Errorf(
				"students deleted remotely, but could not mark job %d done: %w",
				job.ID,
				err,
			)
		}
	}

	return nil
}

// syncStudent performs an upsert-style synchronization.
// If the student exists remotely, update it.
// Otherwise, append it.
func (p *PushService) syncStudent(gateway *google.StudentGateway, student domain.Student) error {

	existing, err := gateway.FindStudent(student.StudentID)
	if err != nil {
		return fmt.Errorf(
			"find student %s: %w",
			student.StudentID,
			err,
		)
	}

	if existing == nil {
		if err := gateway.AppendStudent(student); err != nil {
			return fmt.Errorf(
				"append student %s: %w",
				student.StudentID,
				err,
			)
		}

		return nil
	}

	if err := gateway.UpdateStudent(student); err != nil {
		return fmt.Errorf(
			"update student %s: %w",
			student.StudentID,
			err,
		)
	}

	return nil
}

func (p *PushService) createStudent(student domain.Student) error {

	gateway, err := p.getGateway()
	if err != nil {
		return fmt.Errorf("get student gateway: %w", err)
	}

	if err := gateway.AppendStudent(student); err != nil {
		return fmt.Errorf(
			"append student %s: %w",
			student.StudentID,
			err,
		)
	}

	return nil
}

func (p *PushService) updateStudent(student domain.Student) error {

	gateway, err := p.getGateway()
	if err != nil {
		return fmt.Errorf("get student gateway: %w", err)
	}

	if err := gateway.UpdateStudent(student); err != nil {
		return fmt.Errorf(
			"update student %s: %w",
			student.StudentID,
			err,
		)
	}

	return nil
}
func (p *PushService) deleteStudent(student domain.Student) error {

	gateway, err := p.getGateway()
	if err != nil {
		return fmt.Errorf("get student gateway: %w", err)
	}

	if err := gateway.DeleteStudent(student.StudentID); err != nil {
		return fmt.Errorf(
			"update student %s: %w",
			student.StudentID,
			err,
		)
	}

	return nil
}

// processResult will handle result synchronization.
func (p *PushService) processResult(job domain.SyncJob) error {

	// We will implement this after seeing
	// the ResultGateway methods.
	fmt.Println("Proceesing result sync job:", job.ID)

	return fmt.Errorf(
		"result synchronization is not implemented yet",
	)
}

// Helper funcs

// func (p *PushService) getGateway(student domain.Student) (*google.StudentGateway, error) {

// 	gatewayValue, err := p.factory.Create("student")
// 	if err != nil {
// 		return nil, fmt.Errorf(
// 			"create student gateway: %w",
// 			err,
// 		)
// 	}

// 	gateway, ok := gatewayValue.(*google.StudentGateway)
// 	if !ok {
// 		return nil, fmt.Errorf(
// 			"invalid student gateway type %T",
// 			gatewayValue,
// 		)
// 	}

// 	if err := gateway.UpdateStudent(student); err != nil {
// 		return nil, fmt.Errorf(
// 			"update student %s: %w",
// 			student.StudentID,
// 			err,
// 		)
// 	}

// 	return gateway, nil
// }

func (p *PushService) getGateway() (*google.StudentGateway, error) {
	gatewayValue, err := p.factory.Create("student")
	if err != nil {
		return nil, fmt.Errorf(
			"create student gateway: %w",
			err,
		)
	}

	gateway, ok := gatewayValue.(*google.StudentGateway)
	if !ok {
		return nil, fmt.Errorf(
			"invalid student gateway type %T",
			gatewayValue,
		)
	}

	return gateway, nil
}
