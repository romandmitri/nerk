# nerk-core

## Installation (Ubuntu)

Installing `go` is **required** for:

- IDE support (ie: autocompletion).
- Using `$GOPATH` on host machine to cache packages.

```
sudo snap install go --channel=1.20/stable --classic
sudo snap refresh go --channel=1.20/stable --classic // alternative
```

Update your `~/.profile` file with the following:

```
export GOPATH=$(go env GOPATH)
export GOROOT=$(go env GOROOT)
export PATH=$PATH:$GOROOT/bin:$GOPATH/bin
```

> The `$GOPATH` is necessary to make volume mount into `nerk-core` containers...and yes,
> you should **restart your computer** for changes to affect in ALL appropriate terminals (ie: IDE).

## Execute

```
make local-run runner=mnist-v1
make local-run runner=mnist-v2
make local-run runner=cifar10-v1
```
