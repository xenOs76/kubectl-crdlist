package k8s

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xenos76/kubectl-crdlist/internal/model"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/dynamic/fake"
	k8stesting "k8s.io/client-go/testing"
)

func TestNewClient(t *testing.T) {
	t.Run("invalid kubeconfig returns error", func(t *testing.T) {
		badPath := filepath.Join(t.TempDir(), "bad-kubeconfig")
		require.NoError(t, os.WriteFile(badPath, []byte(":\n\t["), 0o600))

		flags := genericclioptions.NewConfigFlags(true)
		flags.KubeConfig = &badPath

		client, err := NewClient(flags)
		require.Error(t, err)
		assert.Nil(t, client)
		assert.Contains(t, err.Error(), "failed to get rest config")
	})

	t.Run("valid kubeconfig initializes client", func(t *testing.T) {
		kubeconfig := `apiVersion: v1
kind: Config
clusters:
- name: local
  cluster:
    server: https://127.0.0.1:6443
contexts:
- name: local
  context:
    cluster: local
    user: local
current-context: local
users:
- name: local
  user:
    token: test-token
`
		kcPath := filepath.Join(t.TempDir(), "kubeconfig")
		require.NoError(t, os.WriteFile(kcPath, []byte(kubeconfig), 0o600))

		flags := genericclioptions.NewConfigFlags(true)
		flags.KubeConfig = &kcPath

		client, err := NewClient(flags)
		require.NoError(t, err)
		require.NotNil(t, client)
		assert.NotNil(t, client.Dynamic)
		assert.NotNil(t, client.Discovery)
		assert.Equal(t, flags, client.ConfigFlags)
	})
}

func TestListCRDsErrorAndInvalidItems(t *testing.T) {
	crdGVR := schema.GroupVersionResource{
		Group:    "apiextensions.k8s.io",
		Version:  "v1",
		Resource: "customresourcedefinitions",
	}

	t.Run("list error", func(t *testing.T) {
		dyn := fake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{crdGVR: "CustomResourceDefinitionList"},
		)
		dyn.PrependReactor("list", "customresourcedefinitions", func(k8stesting.Action) (bool, runtime.Object, error) {
			return true, nil, errors.New("api unreachable")
		})

		k := &Client{Dynamic: dyn}
		crds, err := k.ListCRDs(context.Background())
		require.Error(t, err)
		assert.Nil(t, crds)
		assert.Contains(t, err.Error(), "failed to list CRDs")
	})

	t.Run("skips malformed CRD items", func(t *testing.T) {
		badCRD := &unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "apiextensions.k8s.io/v1",
				"kind":       "CustomResourceDefinition",
				"metadata":   map[string]any{"name": "broken.example.com"},
			},
		}
		dyn := fake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{crdGVR: "CustomResourceDefinitionList"},
			badCRD,
		)

		k := &Client{Dynamic: dyn}
		crds, err := k.ListCRDs(context.Background())
		require.NoError(t, err)
		assert.Empty(t, crds)
	})
}

func TestListResourcesAndFetchYAMLErrorsAndClusterScoped(t *testing.T) {
	gvr := schema.GroupVersionResource{Group: "example.com", Version: "v1", Resource: "widgets"}
	crd := model.CRDInfo{
		Name:       "widgets.example.com",
		Group:      "example.com",
		Version:    "v1",
		Resource:   "widgets",
		Namespaced: false,
	}

	t.Run("list resources returns error", func(t *testing.T) {
		dyn := fake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{gvr: "WidgetList"},
		)
		dyn.PrependReactor("list", "widgets", func(k8stesting.Action) (bool, runtime.Object, error) {
			return true, nil, errors.New("forbidden")
		})

		k := &Client{Dynamic: dyn}
		_, err := k.ListResources(context.Background(), crd, "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to list resources")
	})

	t.Run("cluster-scoped FetchResourceYAML succeeds", func(t *testing.T) {
		obj := &unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "example.com/v1",
				"kind":       "Widget",
				"metadata":   map[string]any{"name": "global-widget"},
				"spec":       map[string]any{"size": "large"},
			},
		}
		dyn := fake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{gvr: "WidgetList"},
			obj,
		)

		k := &Client{Dynamic: dyn}
		out, err := k.FetchResourceYAML(context.Background(), crd, "global-widget", "")
		require.NoError(t, err)
		assert.Contains(t, out, "size: large")
	})

	t.Run("FetchResourceYAML not found returns error", func(t *testing.T) {
		dyn := fake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{gvr: "WidgetList"},
		)

		k := &Client{Dynamic: dyn}
		_, err := k.FetchResourceYAML(context.Background(), crd, "missing", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get resource")
	})
}

func TestGetStringAndGetSliceNonMapIntermediate(t *testing.T) {
	obj := map[string]any{
		"metadata": "not-a-map",
		"spec":     123,
	}

	_, ok := getString(obj, "metadata", "name")
	assert.False(t, ok)

	_, ok = getSlice(obj, "spec", "versions")
	assert.False(t, ok)
}

func TestEditorCommandFallbacks(t *testing.T) {
	tests := []struct {
		name       string
		kubeEditor string
		editor     string
		visual     string
		shell      string
		wantShell  string
		wantCmd    string
	}{
		{
			name:      "falls back to EDITOR",
			editor:    "vim",
			shell:     "/bin/bash",
			wantShell: "/bin/bash",
			wantCmd:   `vim "$1"`,
		},
		{
			name:      "falls back to VISUAL",
			visual:    "code --wait",
			shell:     "/bin/sh",
			wantShell: "/bin/sh",
			wantCmd:   `code --wait "$1"`,
		},
		{
			name:      "falls back to vi and /bin/sh",
			wantShell: "/bin/sh",
			wantCmd:   `vi "$1"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("KUBE_EDITOR", tt.kubeEditor)
			t.Setenv("EDITOR", tt.editor)
			t.Setenv("VISUAL", tt.visual)
			t.Setenv("SHELL", tt.shell)

			cmd, err := editorCommand(context.Background(), "/tmp/a.yaml")
			require.NoError(t, err)
			assert.Equal(t, tt.wantShell, cmd.Path)
			assert.Equal(t, []string{"-c", tt.wantCmd, "--", "/tmp/a.yaml"}, cmd.Args[1:])
		})
	}
}

func TestReadObjectIdentityErrors(t *testing.T) {
	tests := []struct {
		name    string
		obj     map[string]any
		wantErr string
	}{
		{
			name:    "missing apiVersion",
			obj:     map[string]any{"kind": "Widget"},
			wantErr: "missing apiVersion",
		},
		{
			name:    "missing kind",
			obj:     map[string]any{"apiVersion": "example.com/v1"},
			wantErr: "missing kind",
		},
		{
			name:    "missing metadata.name",
			obj:     map[string]any{"apiVersion": "example.com/v1", "kind": "Widget"},
			wantErr: "missing metadata.name",
		},
		{
			name: "non-string metadata.name",
			obj: map[string]any{
				"apiVersion": "example.com/v1",
				"kind":       "Widget",
				"metadata":   map[string]any{"name": 42},
			},
			wantErr: "metadata.name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := readObjectIdentity(tt.obj)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestValidateEditIdentityInvalidAndKindChange(t *testing.T) {
	session := &EditSession{
		origAPIVersion: "example.com/v1",
		origKind:       "Widget",
		origName:       "my-widget",
	}

	t.Run("invalid edited manifest", func(t *testing.T) {
		err := validateEditIdentity(session, map[string]any{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "edited manifest is invalid")
	})

	t.Run("changed kind", func(t *testing.T) {
		err := validateEditIdentity(session, map[string]any{
			"apiVersion": "example.com/v1",
			"kind":       "Gadget",
			"metadata":   map[string]any{"name": "my-widget"},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "kind")
	})
}

func TestBeginResourceEditEdgeCases(t *testing.T) {
	gvr := schema.GroupVersionResource{Group: "example.com", Version: "v1", Resource: "widgets"}
	crd := model.CRDInfo{Group: "example.com", Version: "v1", Resource: "widgets", Namespaced: false}

	t.Run("getResource error", func(t *testing.T) {
		dyn := fake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{gvr: "WidgetList"},
		)
		k := &Client{Dynamic: dyn}

		session, cmd, err := k.BeginResourceEdit(context.Background(), crd, model.ResourceInfo{Name: "missing"})
		require.Error(t, err)
		assert.Nil(t, session)
		assert.Nil(t, cmd)
	})

	t.Run("invalid object identity", func(t *testing.T) {
		dyn := fake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{gvr: "WidgetList"},
		)
		dyn.PrependReactor("get", "widgets", func(k8stesting.Action) (bool, runtime.Object, error) {
			return true, &unstructured.Unstructured{
				Object: map[string]any{
					"apiVersion": "example.com/v1",
					"metadata":   map[string]any{"name": "no-kind"},
				},
			}, nil
		})

		k := &Client{Dynamic: dyn}

		session, cmd, err := k.BeginResourceEdit(context.Background(), crd, model.ResourceInfo{Name: "no-kind"})
		require.Error(t, err)
		assert.Nil(t, session)
		assert.Nil(t, cmd)
		assert.Contains(t, err.Error(), "invalid resource manifest")
	})
}

func TestCompleteResourceEditErrors(t *testing.T) {
	t.Run("unreadable file", func(t *testing.T) {
		k := &Client{}
		err := k.CompleteResourceEdit(context.Background(), &EditSession{
			tempFile: filepath.Join(t.TempDir(), "does-not-exist.yaml"),
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to read edited manifest")
	})

	t.Run("invalid YAML", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "bad.yaml")
		require.NoError(t, os.WriteFile(p, []byte(":::bad-yaml\n\t["), 0o600))

		k := &Client{}
		err := k.CompleteResourceEdit(context.Background(), &EditSession{tempFile: p})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to parse edited manifest")
	})

	t.Run("identity mismatch", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "mismatch.yaml")
		content := "apiVersion: example.com/v1\nkind: Other\nmetadata:\n  name: w\n"
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))

		k := &Client{}
		err := k.CompleteResourceEdit(context.Background(), &EditSession{
			tempFile:       p,
			origAPIVersion: "example.com/v1",
			origKind:       "Widget",
			origName:       "w",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot change resource identity")
	})
}

func TestCompleteResourceEditClusterScopedAndAPIError(t *testing.T) {
	gvr := schema.GroupVersionResource{Group: "example.com", Version: "v1", Resource: "widgets"}
	obj := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "example.com/v1",
			"kind":       "Widget",
			"metadata":   map[string]any{"name": "global-w"},
			"spec":       map[string]any{"v": "1"},
		},
	}
	dyn := fake.NewSimpleDynamicClientWithCustomListKinds(
		runtime.NewScheme(),
		map[schema.GroupVersionResource]string{gvr: "WidgetList"},
		obj,
	)
	k := &Client{Dynamic: dyn}

	p := filepath.Join(t.TempDir(), "cluster.yaml")
	content := "apiVersion: example.com/v1\nkind: Widget\nmetadata:\n  name: global-w\nspec:\n  v: \"2\"\n"
	require.NoError(t, os.WriteFile(p, []byte(content), 0o600))

	err := k.CompleteResourceEdit(context.Background(), &EditSession{
		tempFile:       p,
		origAPIVersion: "example.com/v1",
		origKind:       "Widget",
		origName:       "global-w",
		gvr:            gvr,
		namespaced:     false,
	})
	require.NoError(t, err)

	dyn.PrependReactor("update", "widgets", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("conflict")
	})

	p2 := filepath.Join(t.TempDir(), "cluster2.yaml")
	require.NoError(t, os.WriteFile(p2, []byte(content), 0o600))

	err = k.CompleteResourceEdit(context.Background(), &EditSession{
		tempFile:       p2,
		origAPIVersion: "example.com/v1",
		origKind:       "Widget",
		origName:       "global-w",
		gvr:            gvr,
		namespaced:     false,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to apply edited resource")
}
