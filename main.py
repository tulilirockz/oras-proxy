import os
import json
import subprocess
from fastapi import FastAPI, Request
from fastapi.responses import StreamingResponse
import logging

app = FastAPI()


# This is the crux of the entire proxy service, we need to find a manifest given a particular DDI rawfile name, we _need_ to hardcode things here because else we won't be able to define any kind of data out of the string given to the service.
def parse_registry_image(
    request_path_full: str, base_registry: str
) -> str | None:
    if request_path_full == "SHA256SUMS":
        target_image = f"{base_registry}/{request_path_full.lower().replace('.', '-')}:latest"
        return target_image

    path_underscores = request_path_full.split(sep="_")
    image_version = path_underscores[1]
    image_architecture_systemd = path_underscores[2].split(".")[0]

    if len(path_underscores) < 3:
        print("Could not parse format properly")
        return

    # This is so jank Oh My God
    if request_path_full.split(".")[-1] == "efi":
        # MatchPattern=%M_@v_%a.efi
        # We are dealing with an UKI now
        return (
            f"{base_registry}/uki:{image_version}_{image_architecture_systemd}"
        )
    elif len(request_path_full.split("_")) == 4:
        # MatchPattern=%M_sysext-name-here_@v_%a.raw
        image_version = path_underscores[2]
        image_architecture_systemd = path_underscores[3].split(".")[0]

        return f"{base_registry}/{path_underscores[1]}:{image_version}_{image_architecture_systemd}"
    else:
        # MatchPattern=%M_@v_%a.usr-%a.@u.raw
        component_name_full = (
            path_underscores[2]
            .split(".")[1]
            .replace(f"-{image_architecture_systemd}", "")
        )
        guid_partition = path_underscores[2].split(".")[2]

        return f"{base_registry}/{component_name_full}:{image_version}_{image_architecture_systemd}_{guid_partition}"


def str_to_log(var: str):
    return {
        "debug": logging.DEBUG,
        "info": logging.INFO,
        "fatal": logging.FATAL,
        "critical": logging.CRITICAL,
        "warn": logging.WARNING,
        "warning": logging.WARNING,
    }.get(var.lower(), logging.DEBUG)


@app.get("/{_:path}", response_class=StreamingResponse)
def main(request: Request):
    logger = logging.getLogger(__name__)

    logging.basicConfig(
        level=str_to_log(os.environ.get("ORAS_PROXY_LOG_LEVEL", "debug"))
    )

    try:
        base_registry = os.environ["ORAS_PROXY_REGISTRY"]
        logging.debug(f"Registry: {base_registry}")
    except KeyError:
        logging.error(
            "Misconfigured environment does not contain default registry for images"
        )
        return

    try:
        oras_binary = os.environ.get("ORAS_PROXY_ORAS_BINARY", "oras")
        logging.debug(f"Oras binary: {oras_binary}")
    except KeyError:
        logging.error("Invalid oras binary")
        return

    # FIXME: THIS IS _NOT_ a good, portable implementation, figure out a better way of handling that later.
    request_path_full: str = request.url.path[1:]
    logging.debug(f"Full request: {request_path_full}")
    try:
        registry_image = parse_registry_image(request_path_full, base_registry)
    except IndexError:
        logging.error("Failed parsing image")
        return

    logging.info(f"Fetching manifest for image: {registry_image}")

    if not registry_image:
        logging.error("Failed parsing image")
        return

    fetched_manifest = subprocess.run(
        [
            oras_binary,
            "manifest",
            "fetch",
            registry_image,
        ],
        capture_output=True,
    ).stdout

    if fetched_manifest == b"":
        logger.error("Manifest failed to be fetched")
        return

    if not fetched_manifest:
        logger.error(f"Failed fetching manifest for image {registry_image}")
        return
    logging.debug(f"Fetched manifest: {fetched_manifest}")

    try:
        manifest_config = json.loads(fetched_manifest)
        selected_artifact = manifest_config["layers"][0]["digest"]
    except:
        logger.error(f"Fetched manifest is invalid: {registry_image}")
        return
    logging.debug(f"Manifest configuration found: {manifest_config}")

    with subprocess.Popen(
        [
            oras_binary,
            "blob",
            "fetch",
            f"{registry_image}@{selected_artifact}",
            "--no-tty",
            "-o",
            "/dev/stdout",
        ],
        stdout=subprocess.PIPE,
    ) as process:
        logging.info(
            f"Fetching manifest for client {registry_image}@{selected_artifact}"
        )
        while True:
            if process.stdout:
                ARBITRARY_NUMBER_OF_BYTES = (
                    5000  # FIXME: Find out a better number?
                )
                c = process.stdout.read(ARBITRARY_NUMBER_OF_BYTES)
            else:
                logging.error("Stdout is closed")
                return
            if not c:
                break
            yield c
