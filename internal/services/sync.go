package services

type SyncService struct {
	push *PushService
	pull *PullService
}

func NewSyncService(
	push *PushService,
	pull *PullService,
) *SyncService {

	return &SyncService{
		push: push,
		pull: pull,
	}
}

func (s *SyncService) InitialSync() error {
	return s.pull.SyncStudents()
}

func (s *SyncService) RunFullSync() error {

	if err := s.push.ProcessQueue(); err != nil {
		return err
	}

	if err := s.pull.SyncStudents(); err != nil {
		return err
	}

	return nil
}

func (s *SyncService) RunPushSync() error {
	return s.push.ProcessQueue()
}

func (s *SyncService) RunPullSync() error {
	return s.pull.SyncStudents()
}

func (s *SyncService) RunUpdate() error {
	if err := s.push.ProcessQueue(); err != nil {
		return err
	}

	if err := s.pull.SyncStudents(); err != nil {
		return err
	}

	return nil
}
