package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunSuccess(t *testing.T) {
	origExec := executeFn

	t.Cleanup(func() { executeFn = origExec })

	executeFn = func() error { return nil }

	var stderr bytes.Buffer

	code := run(&stderr)

	assert.Equal(t, 0, code)
	assert.Empty(t, stderr.String())
}

func TestRunError(t *testing.T) {
	origExec := executeFn

	t.Cleanup(func() { executeFn = origExec })

	executeFn = func() error { return errors.New("boom") }

	var stderr bytes.Buffer

	code := run(&stderr)

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr.String(), "Error: boom")
}

func TestMainSuccessAndError(t *testing.T) {
	origExec := executeFn
	origExit := exitFn

	t.Cleanup(func() {
		executeFn = origExec
		exitFn = origExit
	})

	t.Run("success does not call exit", func(t *testing.T) {
		called := false
		executeFn = func() error { return nil }
		exitFn = func(int) { called = true }

		main()

		assert.False(t, called)
	})

	t.Run("error calls exit with 1", func(t *testing.T) {
		var exitCode int

		executeFn = func() error { return errors.New("failed") }
		exitFn = func(code int) { exitCode = code }

		main()

		require.Equal(t, 1, exitCode)
	})
}
