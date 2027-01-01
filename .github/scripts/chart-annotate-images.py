#!/usr/bin/env python3
"""Append the per-release artifacthub.io/images annotation to a chart's Chart.yaml.

The annotation is not committed because its image tags follow the chart's
appVersion, and it is appended rather than templated because Chart.yaml keeps
`annotations:` as its last top-level key on purpose.

Usage: chart-annotate-images.py <chart-dir> <registry-address> <registry-project>
"""

import re
import sys
from pathlib import Path

COMPONENTS = ["core", "jobservice", "exporter", "portal", "registry"]
# Mirrors harbor.registry.preGCAPI: the chart still runs the registryctl
# sidecar for appVersions before the release that added the GC deletion API.
GC_API_VERSION = (2, 17, 0)
RELEASE_TAG = re.compile(r"^v?(\d+)\.(\d+)\.(\d+)(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$")


def fail(msg: str) -> None:
    print(msg, file=sys.stderr)
    sys.exit(1)


def app_version(chart_yaml: str) -> str:
    match = re.search(r"^appVersion:\s*(\S+)", chart_yaml, re.MULTILINE)
    # Both quote styles are valid YAML here, and a leftover quote would sail
    # through into every image tag, so validate the result rather than trust it.
    version = match.group(1).strip("\"'") if match else ""
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", version):
        fail(f"Unusable appVersion in Chart.yaml: '{version}'")
    return version


def scanner_image(helpers: str) -> str:
    """The Trivy adapter image from the 8gcr preset of harbor.image.sourceMap."""
    start = helpers.find('define "harbor.image.sourceMap"')
    block = re.search(r"^8gcr:\n((?:[ \t].*\n)+)", helpers[start:], re.MULTILINE) if start >= 0 else None
    body = block.group(1) if block else ""
    registry = re.search(r"^  registry: (\S+)", body, re.MULTILINE)
    repo = re.search(r"^    trivy: (?!v\d)(\S+)", body, re.MULTILINE)
    tag = re.search(r"^    trivy: (v\d\S*)", body, re.MULTILINE)
    image = f"{registry and registry[1]}/{repo and repo[1]}:{tag and tag[1]}"
    if not re.fullmatch(r"[a-z0-9.-]+/[a-z0-9._/-]+:v\d[A-Za-z0-9._-]*", image):
        fail(f"Unusable harbor-scanner-trivy image in _helpers.tpl: '{image}'")
    return image


def main() -> None:
    if len(sys.argv) != 4:
        fail(__doc__.strip().splitlines()[-1])
    chart_dir, registry_address, registry_project = sys.argv[1:]
    chart_path = Path(chart_dir, "Chart.yaml")
    chart_yaml = chart_path.read_text()

    # The append is only correct while `annotations:` is the final top-level key.
    # Any key added after it would swallow the block, and a map-valued key would
    # swallow it without a YAML error, so fail loudly here instead.
    keys = re.findall(r"^([A-Za-z][^:]*):", chart_yaml, re.MULTILINE)
    if not keys or keys[-1] != "annotations":
        fail(f"Chart.yaml must keep 'annotations' as its last top-level key (found '{keys[-1] if keys else ''}').")

    version = app_version(chart_yaml)
    components = list(COMPONENTS)
    release = RELEASE_TAG.match(version)
    if release and tuple(int(release[i]) for i in (1, 2, 3)) < GC_API_VERSION:
        components.insert(2, "registryctl")

    lines = ["  artifacthub.io/images: |"]
    for component in components:
        name = f"harbor-{component}"
        lines += [f"    - name: {name}", f"      image: {registry_address}/{registry_project}/{name}:{version}"]
    trivy = scanner_image(Path(chart_dir, "templates", "_helpers.tpl").read_text())
    lines += ["    - name: harbor-scanner-trivy", f"      image: {trivy}"]

    if not chart_yaml.endswith("\n"):
        chart_yaml += "\n"
    chart_path.write_text(chart_yaml + "\n".join(lines) + "\n")
    print(f"Annotated {chart_path} with images for appVersion {version}")


if __name__ == "__main__":
    main()
