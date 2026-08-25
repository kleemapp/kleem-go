package wallet

import kleemcommon "github.com/kleemapp/kleem-go/common"

func (s *Service) PausableName() string { return "wallet" }

func (s *Service) Pause() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started || s.paused {
		return nil
	}
	s.stopBackgroundWorkers()
	s.paused = true
	return nil
}

func (s *Service) Resume() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started || !s.paused {
		return nil
	}
	if err := s.startBackgroundWorkers(); err != nil {
		return err
	}
	s.paused = false
	return nil
}

func (s *Service) PausableState() kleemcommon.ServiceState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.started {
		return kleemcommon.ServiceStateStopped
	}
	if s.paused {
		return kleemcommon.ServiceStatePaused
	}
	return kleemcommon.ServiceStateRunning
}
