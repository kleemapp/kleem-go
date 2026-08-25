package kleemgo

import (
	"github.com/kleemapp/kleem-go/internal/logutils"
	"github.com/kleemapp/kleem-go/pkg/backend"
)

var kleemBackend = backend.NewKleemBackend(logutils.ZapLogger())
