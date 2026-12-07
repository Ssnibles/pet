package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTerminalRejectsAPipe(t *testing.T) {
	_, err := Terminal(strings.NewReader(""), "parameter form")
	assert.ErrorContains(t, err, "the parameter form needs a terminal")
}

func TestIsTerminalRejectsABuffer(t *testing.T) {
	assert.False(t, IsTerminal(&bytes.Buffer{}))
}
