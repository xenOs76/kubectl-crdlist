package cmd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xenos76/kubectl-crdlist/internal/k8s"
	"github.com/xenos76/kubectl-crdlist/internal/ui"
	"k8s.io/cli-runtime/pkg/genericclioptions"
)

func TestNewRootCmdVersion(t *testing.T) {
	origVersion := Version

	t.Cleanup(func() { Version = origVersion })

	Version = "1.2.3-test"

	var out bytes.Buffer

	c := newRootCmd(nil, nil)
	c.SetOut(&out)
	c.SetArgs([]string{"--version"})

	require.NoError(t, c.Execute())
	assert.Contains(t, out.String(), "1.2.3-test")
}

func TestNewRootCmdClientError(t *testing.T) {
	clientErr := errors.New("no kubeconfig")
	c := newRootCmd(
		func(*genericclioptions.ConfigFlags) (*k8s.Client, error) {
			return nil, clientErr
		},
		func(context.Context, tea.Model) error {
			t.Fatal("program runner should not be called")

			return nil
		},
	)
	c.SetArgs([]string{})

	err := c.Execute()
	require.ErrorIs(t, err, clientErr)
}

func TestNewRootCmdRunOutcomes(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		runErr  error
		wantNS  string
		wantErr bool
	}{
		{name: "success with explicit namespace", args: []string{"-n", "custom-ns"}, wantNS: "custom-ns"},
		{name: "ignores context.Canceled", args: []string{"-n", "demo"}, runErr: context.Canceled, wantNS: "demo"},
		{
			name:   "ignores wrapped context canceled text",
			args:   []string{"-n", "demo"},
			runErr: errors.New("program aborted: context canceled"),
			wantNS: "demo",
		},
		{
			name:    "propagates runtime error",
			args:    []string{"-n", "demo"},
			runErr:  errors.New("tty unavailable"),
			wantNS:  "demo",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotModel ui.Model

			c := newRootCmd(
				func(*genericclioptions.ConfigFlags) (*k8s.Client, error) { return &k8s.Client{}, nil },
				func(_ context.Context, m tea.Model) error {
					var ok bool

					gotModel, ok = m.(ui.Model)
					require.True(t, ok, "expected ui.Model, got %T", m)

					return tt.runErr
				},
			)
			c.SetArgs(tt.args)
			c.SilenceErrors = true
			c.SilenceUsage = true

			err := c.Execute()
			if tt.wantErr {
				require.EqualError(t, err, tt.runErr.Error())
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.wantNS, gotModel.CurrentNamespace)
		})
	}
}

func TestNewRootCmdNamespaceFallback(t *testing.T) {
	t.Setenv("KUBECONFIG", t.TempDir()+"/nonexistent-kubeconfig")

	var gotModel ui.Model

	c := newRootCmd(
		func(*genericclioptions.ConfigFlags) (*k8s.Client, error) { return &k8s.Client{}, nil },
		func(_ context.Context, m tea.Model) error {
			var ok bool

			gotModel, ok = m.(ui.Model)
			require.True(t, ok)

			return nil
		},
	)
	c.SetArgs([]string{})

	require.NoError(t, c.Execute())
	assert.Equal(t, "default", gotModel.CurrentNamespace)
}

func TestExecuteVersionFlag(t *testing.T) {
	origArgs := os.Args

	t.Cleanup(func() { os.Args = origArgs })

	os.Args = []string{"kubectl-crdlist", "--version"}

	require.NoError(t, Execute())
}
