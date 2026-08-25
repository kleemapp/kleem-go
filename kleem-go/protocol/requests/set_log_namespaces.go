package requests

import (
	"github.com/kleemapp/kleem-go/internal/logutils"
)

type SetLogNamespaces struct {
	LogNamespaces string `json:"logNamespaces"`
}

func (c *SetLogNamespaces) Validate() error {
	return logutils.ValidateNamespaces(c.LogNamespaces)
}
