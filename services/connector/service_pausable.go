package connector

import kleemcommon "github.com/kleemapp/kleem-go/common"

func (s *Service) PausableName() string { return "connector" }

func (s *Service) Pause() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.paused {
		return nil
	}
	err := s.stopLocked()
	if err == nil {
		s.paused = true
	}
	return err
}

func (s *Service) Resume() error {
	s.mu.Lock()
	if !s.paused {
		s.mu.Unlock()
		return nil
	}
	s.paused = false
	s.started = false
	s.mu.Unlock()
	return s.Start()
}

func (s *Service) PausableState() kleemcommon.ServiceState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.started && !s.paused {
		return kleemcommon.ServiceStateStopped
	}
	if s.paused {
		return kleemcommon.ServiceStatePaused
	}
	return kleemcommon.ServiceStateRunning
}
