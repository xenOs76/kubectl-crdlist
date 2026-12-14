package cmd

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
	"github.com/xenos76/kubectl-crdlist/internal/k8s"
	"github.com/xenos76/kubectl-crdlist/internal/ui"
	"k8s.io/cli-runtime/pkg/genericclioptions"
)

// Version is the build version injected via ldflags.
var Version = "dev"

type (
	clientFactory func(*genericclioptions.ConfigFlags) (*k8s.Client, error)
	programRunner func(context.Context, tea.Model) error
)

func defaultProgramRunner(ctx context.Context, m tea.Model) error {
	p := tea.NewProgram(m, tea.WithContext(ctx))
	_, err := p.Run()

	return err
}

func newRootCmd(newClient clientFactory, runProgram programRunner) *cobra.Command {
	configFlags := genericclioptions.NewConfigFlags(true)

	rootCmd := &cobra.Command{
		Use:     "kubectl-crdlist",
		Short:   "A TUI for browsing Kubernetes CRDs and their instances",
		Version: Version,
		RunE: func(cmd *cobra.Command, _ []string) error {
			k, err := newClient(configFlags)
			if err != nil {
				return err
			}

			ns, _, err := configFlags.ToRawKubeConfigLoader().Namespace()
			if err != nil {
				ns = "default"
			}

			ctx, cancel := context.WithCancel(cmd.Context())
			defer cancel()

			m := ui.NewModel(ctx, cancel, k, ns)

			err = runProgram(ctx, m)
			if err != nil {
				// Ignore context cancellation errors on exit
				if errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "context canceled") {
					return nil
				}

				return err
			}

			return nil
		},
	}

	configFlags.AddFlags(rootCmd.Flags())

	return rootCmd
}

// Execute runs the root command and returns an error if any.
func Execute() error {
	return newRootCmd(k8s.NewClient, defaultProgramRunner).Execute()
}
