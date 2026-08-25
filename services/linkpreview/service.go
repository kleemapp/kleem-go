package linkpreview

import (
	"github.com/ethereum/go-ethereum/rpc"
	"go.uber.org/zap"

	"github.com/kleemapp/kleem-go/internal/db/multiaccounts/settings"
	"github.com/kleemapp/kleem-go/services/linkpreview/unfurlers"
)

type Service struct {
	logger             *zap.Logger
	storage            Settings
	kleemDataProvider unfurlers.KleemDataProvider
}

func NewService(logger *zap.Logger, settingsProvider Settings, kleemDataProvider unfurlers.KleemDataProvider) *Service {
	return &Service{
		logger:             logger,
		storage:            settingsProvider,
		kleemDataProvider: kleemDataProvider,
	}
}

func (s *Service) Start() error {
	return nil
}

func (s *Service) Stop() error {
	return nil
}

func (s *Service) APIs() []rpc.API {
	return []rpc.API{
		{
			Namespace: "linkpreview",
			Version:   "1.0",
			Service: &PublicAPI{
				service: s,
			},
		},
	}
}

func (s *Service) SetKleemDataProvider(provider unfurlers.KleemDataProvider) {
	s.kleemDataProvider = provider
}

func (s *Service) GetTextURLsToUnfurl(text string) *URLsUnfurlPlan {
	mode, err := s.storage.GetUnfurlingMode()
	if err != nil {
		// log the error and keep parsing the text
		s.logger.Error("GetTextURLsToUnfurl: failed to get settings", zap.Error(err))
		mode = settings.URLUnfurlingDisableAll
	}
	return GetTextURLsToUnfurl(text, mode)
}

func (s *Service) UnfurlURLs(urls []string) (UnfurlURLsResponse, error) {
	return UnfurlURLs(urls, nil, s.kleemDataProvider, s.logger)
}
