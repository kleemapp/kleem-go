package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGettingNameFromEnsUsername(t *testing.T) {
	ensName := "test"
	name := GetNameFromEnsUsername(ensName)
	require.Equal(t, ensName, name)

	ensKleemName := "test.stateofus.eth"
	name = GetNameFromEnsUsername(ensKleemName)
	require.Equal(t, ensName, name)

	ensNotKleemName := "test.eth"
	name = GetNameFromEnsUsername(ensNotKleemName)
	require.Equal(t, ensNotKleemName, name)
}
