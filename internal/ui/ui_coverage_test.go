package ui

import (
	"context"
	"errors"
	"os"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xenos76/kubectl-crdlist/internal/k8s"
	"github.com/xenos76/kubectl-crdlist/internal/model"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic/fake"
	k8stesting "k8s.io/client-go/testing"
)

func testCRDClient(t *testing.T, objs ...runtime.Object) (*k8s.Client, *fake.FakeDynamicClient) {
	t.Helper()

	crdGVR := schema.GroupVersionResource{
		Group:    "apiextensions.k8s.io",
		Version:  "v1",
		Resource: "customresourcedefinitions",
	}
	widgetGVR := schema.GroupVersionResource{
		Group:    "example.com",
		Version:  "v1",
		Resource: "widgets",
	}
	gadgetGVR := schema.GroupVersionResource{
		Group:    "example.com",
		Version:  "v1",
		Resource: "gadgets",
	}

	dyn := fake.NewSimpleDynamicClientWithCustomListKinds(
		runtime.NewScheme(),
		map[schema.GroupVersionResource]string{
			crdGVR:    "CustomResourceDefinitionList",
			widgetGVR: "WidgetList",
			gadgetGVR: "GadgetList",
		},
		objs...,
	)

	return &k8s.Client{Dynamic: dyn}, dyn
}

func testFetchModel(t *testing.T) (Model, *fake.FakeDynamicClient) {
	t.Helper()

	crdObj := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "apiextensions.k8s.io/v1",
			"kind":       "CustomResourceDefinition",
			"metadata":   map[string]any{"name": "widgets.example.com"},
			"spec": map[string]any{
				"group": "example.com",
				"names": map[string]any{"plural": "widgets"},
				"versions": []any{
					map[string]any{"name": "v1", "served": true, "storage": true},
				},
			},
		},
	}
	widgetObj := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "example.com/v1",
			"kind":       "Widget",
			"metadata":   map[string]any{"name": "w1", "namespace": "ns1"},
			"spec":       map[string]any{"k": "v"},
		},
	}
	gadgetObj := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "example.com/v1",
			"kind":       "Gadget",
			"metadata":   map[string]any{"name": "g1", "namespace": "ns1"},
		},
	}

	client, dyn := testCRDClient(t, crdObj, widgetObj, gadgetObj)
	widgetCRD := model.CRDInfo{
		Name: "widgets.example.com", Group: "example.com", Version: "v1", Resource: "widgets", Namespaced: true,
	}
	gadgetCRD := model.CRDInfo{
		Name: "gadgets.example.com", Group: "example.com", Version: "v1", Resource: "gadgets", Namespaced: true,
	}
	otherCRD := model.CRDInfo{
		Name: "others.other.io", Group: "other.io", Version: "v1", Resource: "others", Namespaced: true,
	}

	return Model{
		Ctx:              context.Background(),
		K8s:              client,
		CurrentNamespace: "ns1",
		SelectedCRD:      widgetCRD,
		SelectedGroup:    "example.com",
		SelectedRes:      model.ResourceInfo{Name: "w1", Namespace: "ns1", CRD: widgetCRD},
		Crds:             []model.CRDInfo{widgetCRD, gadgetCRD, otherCRD},
	}, dyn
}

func TestInitAndFetchCommands(t *testing.T) {
	m, _ := testFetchModel(t)

	t.Run("Init fetches CRDs", func(t *testing.T) {
		msg := m.Init()()
		loaded, ok := msg.(model.CRDsLoadedMsg)
		require.True(t, ok, "expected CRDsLoadedMsg, got %T", msg)
		require.Len(t, loaded, 1)
		assert.Equal(t, "widgets.example.com", loaded[0].Name)
	})

	t.Run("fetchResources single and all namespaces", func(t *testing.T) {
		loaded, ok := m.fetchResources()().(model.ResourcesLoadedMsg)
		require.True(t, ok)
		require.Len(t, loaded, 1)

		mAll := m
		mAll.AllNamespaces = true
		loadedAll, ok := mAll.fetchResources()().(model.ResourcesLoadedMsg)
		require.True(t, ok)
		require.Len(t, loadedAll, 1)
	})

	t.Run("fetchGroupResources aggregates and sorts", func(t *testing.T) {
		mAll := m
		mAll.AllNamespaces = true
		loaded, ok := mAll.fetchGroupResources()().(model.ResourcesLoadedMsg)
		require.True(t, ok)
		require.Len(t, loaded, 2)
		assert.Equal(t, "g1", loaded[0].Name)
		assert.Equal(t, "w1", loaded[1].Name)
	})

	t.Run("fetchYAML returns YAML", func(t *testing.T) {
		yml, ok := m.fetchYAML()().(model.YAMLLoadedMsg)
		require.True(t, ok)
		assert.Contains(t, string(yml), "k: v")
	})
}

func TestFetchCommandsErrors(t *testing.T) {
	m, dyn := testFetchModel(t)
	dyn.PrependReactor("list", "*", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("list failed")
	})
	dyn.PrependReactor("get", "*", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("get failed")
	})

	_, ok := m.fetchCRDs()().(model.ErrMsg)
	assert.True(t, ok)

	_, ok = m.fetchResources()().(model.ErrMsg)
	assert.True(t, ok)

	_, ok = m.fetchGroupResources()().(model.ErrMsg)
	assert.True(t, ok)

	_, ok = m.fetchYAML()().(model.ErrMsg)
	assert.True(t, ok)
}

func TestSortResources(t *testing.T) {
	m := Model{}
	res := []model.ResourceInfo{
		{Namespace: "b", CRD: model.CRDInfo{Name: "b.io"}, Name: "z"},
		{Namespace: "a", CRD: model.CRDInfo{Name: "b.io"}, Name: "b"},
		{Namespace: "a", CRD: model.CRDInfo{Name: "b.io"}, Name: "a"},
		{Namespace: "a", CRD: model.CRDInfo{Name: "a.io"}, Name: "z"},
	}

	m.sortResources(res)

	assert.Equal(t, "a.io", res[0].CRD.Name)
	assert.Equal(t, "a", res[1].Name)
	assert.Equal(t, "b", res[2].Name)
	assert.Equal(t, "b", res[3].Namespace)
}

func TestWindowSizeCmdAndStartEditError(t *testing.T) {
	assert.Nil(t, windowSizeCmd(0, 24))
	assert.Nil(t, windowSizeCmd(80, 0))
	assert.Equal(t, tea.WindowSizeMsg{Width: 80, Height: 24}, windowSizeCmd(80, 24)())

	client, _ := testCRDClient(t)
	m := Model{
		Ctx:         context.Background(),
		K8s:         client,
		SelectedCRD: model.CRDInfo{Group: "example.com", Version: "v1", Resource: "widgets", Namespaced: true},
		SelectedRes: model.ResourceInfo{Name: "missing", Namespace: "default"},
	}

	newModel, cmd := m.startEdit()
	updated := assertModel(t, newModel)
	assert.Nil(t, cmd)
	require.Error(t, updated.Err)
	assert.False(t, updated.resumingFromEdit)
}

func TestUpdateBasicMessages(t *testing.T) {
	m := Model{State: model.StateCRDList, Height: 24, Width: 80}

	t.Run("WindowSizeMsg", func(t *testing.T) {
		nm, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
		u := assertModel(t, nm)
		assert.Equal(t, 120, u.Width)
		assert.Equal(t, 40, u.Height)
	})

	t.Run("CRDsLoadedMsg sorts by group", func(t *testing.T) {
		crds := model.CRDsLoadedMsg{
			{Group: "z.io", Name: "zs.z.io"},
			{Group: "a.io", Name: "as.a.io"},
		}
		nm, _ := m.Update(crds)
		u := assertModel(t, nm)
		assert.False(t, u.Loading)
		require.Len(t, u.Crds, 2)
		assert.Equal(t, "a.io", u.Crds[0].Group)
	})

	t.Run("ResourcesLoadedMsg", func(t *testing.T) {
		mr := m
		mr.State = model.StateResourceList
		nm, _ := mr.Update(model.ResourcesLoadedMsg{{Name: "r1"}})
		u := assertModel(t, nm)
		assert.False(t, u.Loading)
		require.Len(t, u.FilteredResources, 1)
	})

	t.Run("YAMLLoadedMsg and ErrMsg and default", func(t *testing.T) {
		nm, _ := m.Update(model.YAMLLoadedMsg("apiVersion: v1"))
		u := assertModel(t, nm)
		assert.Equal(t, "apiVersion: v1", u.SelectedYAML)
		assert.False(t, u.Loading)

		nm, _ = u.Update(model.ErrMsg(errors.New("err")))
		u = assertModel(t, nm)
		require.EqualError(t, u.Err, "err")

		nm, cmd := u.Update(struct{}{})
		_ = assertModel(t, nm)
		assert.Nil(t, cmd)
	})
}

func TestUpdateEditFinishedWithSession(t *testing.T) {
	t.Setenv("KUBE_EDITOR", "true")
	t.Setenv("SHELL", "/bin/sh")

	client := testEditK8sClient(t)
	crd := model.CRDInfo{Group: "example.com", Version: "v1", Resource: "widgets", Namespaced: true}
	res := model.ResourceInfo{Name: "my-widget", Namespace: "default"}

	session1, _, err := client.BeginResourceEdit(context.Background(), crd, res)
	require.NoError(t, err)

	m1 := Model{Ctx: context.Background(), K8s: client, editSession: session1}
	nm1, _ := m1.Update(model.EditFinishedMsg{Err: errors.New("editor exited")})
	u1 := assertModel(t, nm1)
	assert.Nil(t, u1.editSession)
	require.Error(t, u1.Err)

	session2, _, err := client.BeginResourceEdit(context.Background(), crd, res)
	require.NoError(t, err)

	session2.Cleanup()

	m2 := Model{Ctx: context.Background(), K8s: client, editSession: session2}
	nm2, _ := m2.Update(model.EditFinishedMsg{})
	u2 := assertModel(t, nm2)
	require.Error(t, u2.Err)

	session3, _, err := client.BeginResourceEdit(context.Background(), crd, res)
	require.NoError(t, err)

	m3 := Model{Ctx: context.Background(), K8s: client, editSession: session3, Width: 80, Height: 24}
	nm3, cmd3 := m3.Update(model.EditFinishedMsg{})
	u3 := assertModel(t, nm3)
	require.NoError(t, u3.Err)
	assert.True(t, u3.Loading)
	assert.NotNil(t, cmd3)
}

func TestFilteringKeyHandling(t *testing.T) {
	m := Model{
		State: model.StateCRDList,
		Mode:  model.ModeFiltering,
		Crds:  []model.CRDInfo{{Name: "alpha.io"}, {Name: "beta.io"}},
	}

	nm, _ := m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	u := assertModel(t, nm)
	assert.Equal(t, "a", u.Filter)
	require.Len(t, u.FilteredCRDs, 2)

	nm, _ = u.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	u = assertModel(t, nm)
	assert.Empty(t, u.Filter)

	nm, _ = u.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	u = assertModel(t, nm)
	assert.Equal(t, model.ModeBrowsing, u.Mode)

	u.Mode = model.ModeFiltering
	nm, _ = u.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	u = assertModel(t, nm)
	assert.Equal(t, model.ModeBrowsing, u.Mode)

	u.Mode = model.ModeFiltering
	_, cmd := u.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	require.NotNil(t, cmd)
}

func TestBrowsingKeyHandling(t *testing.T) {
	cancelled := false
	m := Model{
		State:        model.StateCRDList,
		Mode:         model.ModeBrowsing,
		Cancel:       func() { cancelled = true },
		Crds:         []model.CRDInfo{{Group: "g1", Name: "c1.g1"}},
		FilteredCRDs: []model.CRDInfo{{Group: "g1", Name: "c1.g1"}},
	}

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	assert.Nil(t, cmd)

	nm, _ := m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	u := assertModel(t, nm)
	assert.Equal(t, model.ModeFiltering, u.Mode)

	mErr := m
	mErr.Err = errors.New("boom")
	nmErr, cmdErr := mErr.handleActionKey("g")
	assert.Equal(t, model.StateCRDList, assertModel(t, nmErr).State)
	assert.Nil(t, cmdErr)

	nmGrp, cmdGrp := m.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	uGrp := assertModel(t, nmGrp)
	assert.Equal(t, model.StateGroupResourceList, uGrp.State)
	assert.Equal(t, "g1", uGrp.SelectedGroup)
	assert.NotNil(t, cmdGrp)

	mEmpty := Model{State: model.StateCRDList}
	nmEmpty, cmdEmpty := mEmpty.handleGroupTransition()
	assert.Equal(t, model.StateCRDList, assertModel(t, nmEmpty).State)
	assert.Nil(t, cmdEmpty)

	_, quitCmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})

	assert.True(t, cancelled)
	require.NotNil(t, quitCmd)
}

func TestNamespaceToggleAndEscapeAndEnter(t *testing.T) {
	t.Run("namespace toggle in resource, group, and CRD states", func(t *testing.T) {
		m := Model{State: model.StateResourceList}
		nm, cmd := m.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
		u := assertModel(t, nm)
		assert.True(t, u.AllNamespaces)
		assert.NotNil(t, cmd)

		mg := Model{State: model.StateGroupResourceList}
		nmg, cmdg := mg.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
		ug := assertModel(t, nmg)
		assert.True(t, ug.AllNamespaces)
		assert.NotNil(t, cmdg)

		mc := Model{State: model.StateCRDList}
		_, cmdc := mc.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
		assert.Nil(t, cmdc)
	})

	t.Run("escape navigation across all states", func(t *testing.T) {
		m := Model{State: model.StateYAMLView, SelectedGroup: "g1"}
		m.handleEscape()
		assert.Equal(t, model.StateGroupResourceList, m.State)

		m2 := Model{State: model.StateYAMLView}
		m2.handleEscape()
		assert.Equal(t, model.StateResourceList, m2.State)

		m2.handleEscape()
		assert.Equal(t, model.StateCRDList, m2.State)

		m3 := Model{State: model.StateCRDList, Filter: "abc", CRDFilter: "abc"}
		m3.handleEscape()
		assert.Empty(t, m3.Filter)
		assert.Empty(t, m3.CRDFilter)
	})

	t.Run("enter from resource list to YAML and empty list no-op", func(t *testing.T) {
		m := Model{
			State: model.StateResourceList,
			FilteredResources: []model.ResourceInfo{
				{Name: "r1", Namespace: "ns1", CRD: model.CRDInfo{Name: "c1"}},
			},
		}
		nm, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		u := assertModel(t, nm)
		assert.Equal(t, model.StateYAMLView, u.State)
		assert.NotNil(t, cmd)

		mEmpty := Model{State: model.StateResourceList}
		_, cmdEmpty := mEmpty.handleEnter()
		assert.Nil(t, cmdEmpty)
	})
}

func TestNavigationAllStates(t *testing.T) {
	t.Run("CRD list up/down/page and scroll clamp", func(t *testing.T) {
		m := Model{
			State:        model.StateCRDList,
			FilteredCRDs: make([]model.CRDInfo, 25),
			Height:       14,
		}

		nm, _ := m.Update(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
		u := assertModel(t, nm)
		assert.Equal(t, 15, u.CrdCursor)
		assert.Positive(t, u.CrdScrollOffset)

		nm, _ = u.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
		u = assertModel(t, nm)
		assert.Equal(t, 16, u.CrdCursor)

		nm, _ = u.Update(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
		u = assertModel(t, nm)
		assert.Equal(t, 1, u.CrdCursor)

		nm, _ = u.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
		u = assertModel(t, nm)
		assert.Equal(t, 0, u.CrdCursor)

		u.moveUp(5)
		assert.Equal(t, 0, u.CrdCursor)

		mEmpty := Model{State: model.StateCRDList, Height: 14}
		mEmpty.moveDown(5)
		assert.Equal(t, 0, mEmpty.CrdCursor)
		assert.Equal(t, 0, mEmpty.CrdScrollOffset)
	})

	t.Run("Resource list up/down and scroll clamp", func(t *testing.T) {
		m := Model{
			State:             model.StateResourceList,
			FilteredResources: make([]model.ResourceInfo, 25),
			Height:            14,
		}

		m.moveDown(30)
		assert.Equal(t, 24, m.ResourceCursor)
		assert.Positive(t, m.ResScrollOffset)

		m.moveUp(30)
		assert.Equal(t, 0, m.ResourceCursor)
		assert.Equal(t, 0, m.ResScrollOffset)

		mEmpty := Model{State: model.StateGroupResourceList, Height: 14}
		mEmpty.moveDown(5)
		assert.Equal(t, 0, mEmpty.ResourceCursor)
		assert.Equal(t, 0, mEmpty.ResScrollOffset)
	})

	t.Run("YAML view scroll up/down", func(t *testing.T) {
		m := Model{
			State:        model.StateYAMLView,
			SelectedYAML: "line1\nline2\nline3",
			Height:       14,
		}

		m.moveDown(10)
		assert.Equal(t, 2, m.YamlScrollLine)

		m.moveUp(10)
		assert.Equal(t, 0, m.YamlScrollLine)
	})
}

func TestViewRenderingLists(t *testing.T) {
	t.Run("loading and error views", func(t *testing.T) {
		m := Model{State: model.StateCRDList, Loading: true, Width: 80, Height: 24}
		assert.Contains(t, m.View().Content, "Loading data from cluster")

		mErr := Model{State: model.StateResourceList, Err: errors.New("denied"), Width: 80, Height: 24}
		assert.Contains(t, mErr.View().Content, "'n' to toggle namespace")
	})

	t.Run("CRD list with filtering cursor", func(t *testing.T) {
		m := Model{
			State:  model.StateCRDList,
			Mode:   model.ModeFiltering,
			Filter: "wid",
			Width:  80,
			Height: 24,
			FilteredCRDs: []model.CRDInfo{
				{Group: "example.com", Name: "widgets.example.com"},
				{Group: "example.com", Name: "gadgets.example.com"},
			},
		}
		out := m.View().Content
		assert.Contains(t, out, "FILTERING")
		assert.Contains(t, out, "widgets.example.com")
		assert.Contains(t, out, "[1/2]")
	})

	t.Run("resource list and group resource list", func(t *testing.T) {
		res := []model.ResourceInfo{
			{Name: "r1", Namespace: "", CRD: model.CRDInfo{Name: "widgets.example.com"}},
			{Name: "r2", Namespace: "default", CRD: model.CRDInfo{Name: "widgets.example.com"}},
		}

		mRes := Model{
			State:             model.StateResourceList,
			Mode:              model.ModeFiltering,
			AllNamespaces:     true,
			FilteredResources: res,
			Width:             80,
			Height:            24,
		}
		outRes := mRes.View().Content
		assert.Contains(t, outRes, "all namespaces")
		assert.Contains(t, outRes, "r1")
		assert.Contains(t, outRes, "[1/2]")

		mGrp := Model{
			State:             model.StateGroupResourceList,
			Mode:              model.ModeFiltering,
			SelectedGroup:     "example.com",
			CurrentNamespace:  "default",
			FilteredResources: res,
			Width:             80,
			Height:            24,
		}
		outGrp := mGrp.View().Content
		assert.Contains(t, outGrp, "CRD Group:")
		assert.Contains(t, outGrp, "widgets.example.com")
	})
}

func TestViewRenderingYAMLAndFilters(t *testing.T) {
	m := Model{
		State:          model.StateYAMLView,
		SelectedRes:    model.ResourceInfo{Name: "r1"},
		SelectedYAML:   "apiVersion: example.com/v1\nkind: Widget\nmetadata:\n  name: r1",
		YamlScrollLine: -1,
		Width:          80,
		Height:         24,
	}
	out := m.View().Content
	assert.Contains(t, out, "YAML:")
	assert.Contains(t, out, "e: edit")
	assert.NotEmpty(t, out)

	mGrp := Model{State: model.StateGroupResourceList, Filter: "grp"}
	mGrp.saveFilter()
	assert.Equal(t, "grp", mGrp.GroupResourceFilter)

	mGrp.Filter = ""
	mGrp.loadFilter()
	assert.Equal(t, "grp", mGrp.Filter)

	mGrp.State = model.StateYAMLView
	mGrp.loadFilter()
	assert.Empty(t, mGrp.Filter)

	_, err := os.Stat("kubectl-crdlist-edit-")
	assert.True(t, os.IsNotExist(err))
}

func TestUTF8FilterAndSmallViewport(t *testing.T) {
	m := Model{
		State:  model.StateCRDList,
		Mode:   model.ModeFiltering,
		Height: 0, // before first WindowSizeMsg
		Crds:   []model.CRDInfo{{Name: "café.example.com"}, {Name: "other.example.com"}},
	}

	m.handleDefaultKey("é")
	assert.Equal(t, "é", m.Filter)
	require.Len(t, m.FilteredCRDs, 1)
	assert.Equal(t, "café.example.com", m.FilteredCRDs[0].Name)

	m.handleBackspace()
	assert.Empty(t, m.Filter)

	assert.Equal(t, 1, m.visibleRows())
	m.moveDown(1)
	assert.Equal(t, 1, m.CrdCursor)
	assert.Equal(t, 1, m.CrdScrollOffset)
	assert.Contains(t, m.View().Content, "other.example.com")
}
