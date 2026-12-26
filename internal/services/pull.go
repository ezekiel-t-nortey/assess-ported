package services

import (
	"assess/internal/domain"
	"assess/internal/gateways/google"
	"assess/internal/repositories"
)

type PullService struct {
	studentRepo *repositories.StudentRepository
	gateway     *google.StudentGateway
}

func NewPullService(
	studentRepo *repositories.StudentRepository,
	gateway *google.StudentGateway,
) *PullService {

	return &PullService{
		studentRepo: studentRepo,
		gateway:     gateway,
	}
}

func (p *PullService) SyncStudents() error {

	students, err := p.gateway.ReadStudents()

	if err != nil {
		return err
	}

	for _, remote := range students {

		local, err := p.studentRepo.FindByID(remote.StudentID)

		if err != nil {
			return err
		}

		if local == nil {

			if _, err := p.studentRepo.AddOne(domain.StudentInput{
				FullName: remote.FullName,
				Class:    remote.Class,
			}); err != nil {
				return err
			}

			continue
		}

		if remote.UpdatedAt > local.UpdatedAt {

			if _, err := p.studentRepo.AddOne(domain.StudentInput{
				FullName: remote.FullName,
				Class:    remote.Class,
			}); err != nil {
				return err
			}
		}
	}

	return nil
}
