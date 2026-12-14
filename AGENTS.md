# kubectl-crdlist

kubectl-crdlist is a Krew plugin for kubectl that allows easy and quick access
to CRD resources in a Kubernetes cluster.\

It follows the development guidelines for Krew plugins reported in the
[Introduction to plugin development](https://krew.sigs.k8s.io/docs/developer-guide/develop/plugin-development/).\

It uses Cobra to implement the CLI. The plugin
[kubectl-netshoot](https://github.com/nicolaka/netshoot?tab=readme-ov-file#the-netshoot-kubectl-plugin)
is a reference implementation.\

It relies on `golangci-lint` and unit testing for code validation. Agents are
required to run `golangci-lint run ./...`, write comprehensive unit tests for
all features, run `go test -v ./...`, and ensure a 100% clean report and
successful build before completing any task.

It uses libraries like Charm's BubbleTea and LipGloss or Chroma to implement a
TUI that allows the following tasks:

- Connect to the cluster pointed out by the active Kubernetes context. List and
  describe flows are read-only. In the YAML view, pressing `e` opens the selected
  resource in `KUBE_EDITOR` / `EDITOR` and applies changes via the Kubernetes API.
- Display a list of CRDs active in the current cluster and allow filtering /
  searching the list (as similar as possible to FZF).
- Select a CRD and create a list of related resources active in the cluster, in
  the current namespace or all of them.
- For every selected resource, display the YAML resulting from the equivalent of
  the command `kubectl describe crd-name crd-resource`.
- The YAML is parsed with the Chroma Go library for syntax highlighting. Chroma
  uses the Catppuccin theme as default.
- The workflow allows going from the CRDs list to the list of Resources to YAML
  display/describe of a resource and back without restarting the program.
