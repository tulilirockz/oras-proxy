# oras-proxy

Proxy API for utilizing `oras`-pushed discoverable disk images from OCI registries.

<!-- insert-interactable usage here -->

## Motivation

[Discoverable Disk Images](https://uapi-group.org/specifications/specs/discoverable_disk_image/) can be utilized and fetched by systemd-sysupdate for a variety of purposes, mainly [systemd-sysexts](https://www.freedesktop.org/software/systemd/man/latest/systemd-sysext.html) and [operating systems state](https://github.com/systemd/particleos), they are a robust method of packing the binaries and metadata they need to be properly applied to your system, they are fetched from a HTTP source and then applied to your system, this project implements a HTTP source off of an OCI registry so that infrastructure can be used instead of a bucket or HTTP server, this allows the reutilization of already existing infrastructure for OCI registries for this purpose instead, similarly to what is done with [Bootable Containers](https://bootc.dev/bootc/).

<!-- insert-graph-here -->

## Usage

In order to utilize the provided HTTP source, add `oras-proxy`'s host+port to your `.transfer` file and put it in a supported directory (`/usr`, `/usr/local`, `/run`, `/etc` (...))

```ini
[Transfer]
ProtectVersion=%A

[Source]
Type=url-file
# Oras Proxy's HTTP source here
Path=http://localhost:9676/ 
MatchPattern=%M_@v_%a.usr-%a.@u.raw

[Target]
Type=partition
Path=auto
MatchPattern=%M_@v
MatchPartitionType=usr
PartitionFlags=0
ReadOnly=1
```

## Building and Installation

### OCI Image

```

```

### [Quadlet](https://docs.podman.io/en/v6.1.0/markdown/podman-quadlet.1.html)

You can run `oras-proxy` as a service by utilizing quadlet containers. Apply it to your quadlet storage and start it.

```bash
podman quadlet install
systemctl enable oras-proxy
```

### Source build

```
uv venv
source .venv/bin/activate
fastapi run
```

