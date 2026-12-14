# kubectl-crdlist

[![Go Report Card](https://goreportcard.com/badge/github.com/xenos76/kubectl-crdlist)](https://goreportcard.com/report/github.com/xenos76/kubectl-crdlist)

<p align="center">
    <img width="450" alt="Kubectl CRDlist Logo" src="./assets/img/kubectl_crdlist_logo.png"/></br>
    <b>Kubectl plugin to browse CRDs on Kubernetes</b>
</p>

## Demo

<details>

<p align="center">
    <img alt="Kubectl CRDlist demo" src="./assets/img/kubectl_crdlist.gif"/></br>
</p>

</details>

## Installation

<details>

### Go install

```shell
go install github.com/xenos76/kubectl-crdlist@latest
```

### Manual download

Release binaries and DEB, RPM, APK packages can be downloaded from the
[repo's releases section](https://github.com/xenOs76/kubectl-crdlist/releases).\
Binaries and packages are built for Linux (`amd64`, `arm64`) and macOS
(`arm64`).

### APT (Debian / Ubuntu)

Import the OS76 repository GPG signing key and configure the APT source:

```shell
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://repo.os76.xyz/keys/os76-repo.gpg | sudo tee /etc/apt/keyrings/os76-repo.gpg >/dev/null
cat <<'EOF' | sudo tee /etc/apt/sources.list.d/os76.sources >/dev/null
Types: deb
URIs: https://repo.os76.xyz/apt
Suites: stable
Components: main
Signed-By: /etc/apt/keyrings/os76-repo.gpg
EOF
```

Then install `kubectl-crdlist`:

```shell
sudo apt-get update && sudo apt-get install -y kubectl-crdlist
```

### YUM / DNF (RHEL / Rocky / Fedora)

Configure the signed repository (with both package and metadata GPG
verification enabled):

```shell
cat <<'EOF' | sudo tee /etc/yum.repos.d/os76.repo >/dev/null
[os76]
name=OS76 Yum Repo
baseurl=https://repo.os76.xyz/yum/$basearch/
enabled=1
gpgcheck=1
repo_gpgcheck=1
gpgkey=https://repo.os76.xyz/keys/os76-repo.asc
EOF
```

Then install `kubectl-crdlist`:

```shell
sudo dnf makecache && sudo dnf install -y kubectl-crdlist
```

### APK (Alpine Linux)

Import the OS76 APK RSA signing key and add the repository:

```shell
sudo curl -fsSL https://repo.os76.xyz/keys/repo@os76.xyz.rsa.pub \
  -o /etc/apk/keys/repo@os76.xyz.rsa.pub
echo "https://repo.os76.xyz/apk" | sudo tee -a /etc/apk/repositories >/dev/null
```

Then install `kubectl-crdlist`:

```shell
sudo apk update && sudo apk add kubectl-crdlist
```

### Homebrew

Add Os76 Homebrew repository:

```shell
brew tap xenos76/tap
```

Install `kubectl-crdlist`:

```shell
brew install --casks kubectl-crdlist
```

Note: `kubectl-crdlist` is not configured and signed as a MacOS app. Manual
steps might be needed to enable the execution of the binary.

### Krew

```shell
❯ krew index add os76 https://github.com/xenOs76/krews.git
WARNING: To be able to run kubectl plugins, you need to add
the following to your ~/.bash_profile or ~/.bashrc:

    export PATH="${KREW_ROOT:-$HOME/.krew}/bin:$PATH"

and restart your shell.

WARNING: You have added a new index from "https://github.com/xenOs76/krews.git"
The plugins in this index are not audited for security by the Krew maintainers.
Install them at your own risk.

❯ krew index list
[...]
INDEX     URL
default   https://github.com/kubernetes-sigs/krew-index.git
os76      https://github.com/xenOs76/krews.git

❯ krew update
[...]
Updated the local copy of plugin index.
Updated the local copy of plugin index "os76".

❯ krew search crdlist
[...]
NAME              DESCRIPTION                                         INSTALLED
os76/crdlist      kubectl-crdlist, CRD visualization plugin for K...  no

❯ krew install os76/crdlist
[...]
Updated the local copy of plugin index.
Updated the local copy of plugin index "os76".
Installing plugin: crdlist
Installed plugin: crdlist
\
 | Use this plugin:
 |      kubectl crdlist
 | Documentation:
 |      https://github.com/xenOs76/kubectl-crdlist
/
```

</details>
