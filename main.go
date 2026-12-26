package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"

	"github.com/oras-project/oras-go/v3"
	"github.com/oras-project/oras-go/v3/registry/remote"
)

func parse_registry_image(full_request *string) (string, string, error) {
	if strings.Contains(*full_request, "SHA256SUMS") {
		return fmt.Sprintf("%s", strings.ReplaceAll(strings.ToLower(*full_request), ".", "-")), "latest", nil
	}

	path_underscores := strings.Split(*full_request, "_")
	if len(path_underscores) < 3 {
		return "", "", fmt.Errorf("Failed parsing registry image")
	}

	image_version := path_underscores[1]
	image_architecture_systemd := strings.Split(path_underscores[2], ".")[0]

	// FIXME: Please Figure Out Something Better
	extensions_split := strings.Split(*full_request, ".")
	if extensions_split[len(extensions_split)-1] == "efi" {
		// Now we know we are directly dealing with an UKI/EFI binary

		// If we are handling any addons
		if len(path_underscores) == 4 {
			// MatchPattern=%M_component-name-here_@v_%a.efi
			component_name := path_underscores[1]
			image_version = path_underscores[2]
			image_architecture_systemd = strings.Split(path_underscores[3], ".")[0]
			return fmt.Sprintf("uki-%s", component_name), fmt.Sprintf("%s_%s", image_version, image_architecture_systemd), nil
		}

		// MatchPattern=%M_@v_%a.efi
		return "uki", fmt.Sprintf("%s_%s", image_version, image_architecture_systemd), nil
	} else if len(path_underscores) == 4 {
		// Dealing with regular component
		// MatchPattern=%M_sysext-name-here_@v_%a.raw
		image_version = path_underscores[2]
		image_architecture_systemd = strings.Split(path_underscores[3], ".")[0]
		return path_underscores[1], fmt.Sprintf("%s_%s", image_version, image_architecture_systemd), nil
	} else {
		// `usr`-based component now
		// MatchPattern=%M_@v_%a.usr-%a.@u.raw
		component_name_full := strings.ReplaceAll(strings.Split(path_underscores[2], ".")[1], fmt.Sprintf("-%s", image_architecture_systemd), "")
		guid_partition := strings.Split(path_underscores[2], ".")[2]

		return component_name_full, fmt.Sprintf("%s_%s_%s", image_version, image_architecture_systemd, guid_partition), nil
	}
}

func fetch_blob(base_registry string, requestWriter http.ResponseWriter, request *http.Request, retries int) {
	ctx := request.Context()

	requestWriter.Header().Set("Content-Type", "text/event-stream")
	requestWriter.Header().Set("Cache-Control", "no-cache")
	requestWriter.Header().Set("Connection", "keep-alive")

	requestedRawFile := request.PathValue("image")
	slog.DebugContext(ctx, "Client initialized request", "path", requestedRawFile)

	imageToFetch, tag, err := parse_registry_image(&requestedRawFile)
	if err != nil {
		http.Error(requestWriter, fmt.Sprintf("%s", err), http.StatusBadRequest)
		return
	}
	slog.DebugContext(ctx, "Successfully parsed request", "image", imageToFetch, "tag", tag)

	repo, err := remote.NewRepository(fmt.Sprintf("%s/%s", base_registry, imageToFetch))
	if err != nil {
		http.Error(requestWriter, fmt.Sprintf("%s", err), http.StatusBadRequest)
		return
	}

	_, fetchedManifestContent, err := oras.FetchBytes(ctx, repo, tag, oras.DefaultFetchBytesOptions)
	if err != nil {
		http.Error(requestWriter, fmt.Sprintf("%s", err), http.StatusBadRequest)
		return
	}

	var manifest ocispec.Manifest
	if err := json.Unmarshal(fetchedManifestContent, &manifest); err != nil {
		http.Error(requestWriter, fmt.Sprintf("%s", err), http.StatusBadRequest)
		return
	}

	for _, layer := range manifest.Layers {
		requestWriter.Header().Set("Content-Length", fmt.Sprintf("%d", layer.Size))

		bytesWrittenTotal := 0 // Must be same as layer.Size in the end. We are going to incrementally return a stream because there is no other good way of doing this afaik. FIXME: figure out something something more reliable.
		// Testing this code is particularly difficult because TCP connections last a while. Try getting a VPN and pointing to another country then coming back, it should kill the connection no matter what

	retryLoop: // This is ugly, FIXME: figure out something prettier than using labels here
		for retryNum := range retries {
			blobData, err := repo.Blobs().Fetch(ctx, layer)
			if err != nil {
				slog.ErrorContext(ctx, "Failed fetching blob manifest", "error", err)
				if retryNum != retries {
					slog.ErrorContext(ctx, "Failed writing stream, attemping to resume fetch", "attempt", retryNum)
					continue retryLoop
				}
				return
			}
			defer blobData.Close()

			slog.InfoContext(ctx, "Fetching image", "registry", base_registry, "image", imageToFetch, "tag", tag, "attempt", retryNum)
			if retryNum != 0 {
				slog.DebugContext(ctx, "Resume attempt happening, skipping until bytes requested", "bytes_written", bytesWrittenTotal)
				io.CopyN(io.Discard, blobData, int64(bytesWrittenTotal))
			}

			const chunkSize = 4096 // completely arbitrary, FIXME: figure out better value
			buf := make([]byte, chunkSize)

			for {
				bytesRecieved, err := blobData.Read(buf)
				if bytesRecieved > 0 {
					chunk := buf[:bytesRecieved]
					bytesWrittenTotal = bytesWrittenTotal + bytesRecieved
					if _, werr := requestWriter.Write(chunk); werr != nil {
						slog.Error("Failed writing chunk", "error", werr)
						if retryNum != retries {
							slog.ErrorContext(ctx, "Failed writing stream, attemping to resume fetch", "attempt", retryNum)
							continue retryLoop
						}
						return
					}
				}
				if err == io.EOF {
					break
				}
				if err != nil {
					slog.ErrorContext(ctx, "stream read failed after headers", "error", err)
					if retryNum != retries {
						slog.ErrorContext(ctx, "Failed writing stream, attemping to resume fetch", "attempt", retryNum)
						continue retryLoop
					}
					return
				}
			}
			return
		}
	}
}

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
	ctx := context.Background()

	baseRequest := os.Getenv("ORAS_PROXY_REGISTRY")
	if baseRequest == "" {
		slog.ErrorContext(ctx, "Failed finding registry for fetching image, none specified")
		return
	}

	retries, err := strconv.Atoi(os.Getenv("ORAS_PROXY_RETRIES"))
	if err != nil {
		retries = 5
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/{image}", func(w http.ResponseWriter, r *http.Request) { fetch_blob(baseRequest, w, r, retries) })

	host := os.Getenv("ORAS_PROXY_HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	port := os.Getenv("ORAS_PROXY_PORT")
	if port == "" {
		port = "9676"
	}

	slog.InfoContext(ctx, "Initializing server", "host", host, "port", port, "target_registry", baseRequest)
	err = http.ListenAndServe(fmt.Sprintf("%s:%s", host, port), mux)
	if err != nil {
		slog.Error("Failed initializing server", "error", err)
		return
	}
}
