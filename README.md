# oras-proxy

Proxy API for utilizing `oras`-pushed discoverable disk images from OCI registries.

<img width="1180" height="918" alt="Video showing how oras-proxy can be used" src="https://github.com/user-attachments/assets/c1a0f26d-f7d4-4129-8016-a54f6d38ca6b" />

## Motivation

[Discoverable Disk Images](https://uapi-group.org/specifications/specs/discoverable_disk_image/) can be utilized and fetched by systemd-sysupdate for a variety of purposes, mainly [systemd-sysexts](https://www.freedesktop.org/software/systemd/man/latest/systemd-sysext.html) and [operating systems state](https://github.com/systemd/particleos), they are a robust method of packing the binaries and metadata they need to be properly applied to your system, they are fetched from a HTTP source and then applied to your system, this project implements a HTTP source off of an OCI registry so that infrastructure can be used instead of a bucket or HTTP server, this allows the reutilization of already existing infrastructure for OCI registries for this purpose instead, similarly to what is done with [Bootable Containers](https://bootc.dev/bootc/).

<picture>
  <source width="1359" height="244" srcset="https://github.com/user-attachments/assets/af6b61ad-13a3-42e7-83db-400168ee276e" alt="Diagram showing how Oras Proxy works" media="(prefers-color-scheme: dark)"/>
  <img width="1359" height="244" alt="excalidraw-oproxy-light" src="https://github.com/user-attachments/assets/d093cc55-065e-4ddc-850c-6787125d3cb3" />
</picture>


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

`oras-proxy` can be ran directly via an OCI runtime:

```bash
podman run --rm -it -p 9676:9676 ghcr.io/tulilirockz/oras-proxy:latest
```

### [Quadlet](https://docs.podman.io/en/v6.1.0/markdown/podman-quadlet.1.html)

You can run `oras-proxy` as a service by utilizing quadlet containers. Apply it to your quadlet storage and start it.

```bash
podman quadlet install https://raw.githubusercontent.com/tulilirockz/oras-proxy/refs/heads/main/oras-proxy.container
systemctl enable oras-proxy
```

### Source build

For development, the service can be ran directly via Python: 

```bash
uv venv
source .venv/bin/activate
uv pip install -e .
fastapi run
```

A convenience Justfile is also provided:

```bash
just run-server
```

