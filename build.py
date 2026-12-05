import argparse
import os
import platform
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parent
OS_NAMES = {"linux": "linux", "win32": "windows", "darwin": "darwin"}
ARCH_NAMES = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}
EXE_SUFFIX = {"windows": ".exe"}
LDFLAGS = {"windows": "-s -w -H windowsgui"}
DEFAULT_LDFLAGS = "-s -w"


@dataclass(frozen=True)
class Build:
    name: str
    package: str
    tags: tuple[str, ...] = ()
    cgo_systems: tuple[str, ...] = ()
    systems: tuple[str, ...] = ("linux", "windows", "darwin")


BUILDS = (
    Build("engine", "./cmd/engine", tags=("desktop", "production", "webkit2_41"), cgo_systems=("linux", "darwin")),
    Build("launcher", "./cmd/launcher", systems=("linux",)),
)


def build(spec: Build, goos: str, goarch: str, out: Path) -> Path:
    output = out / f"{goos}-{goarch}" / f"{spec.name}{EXE_SUFFIX.get(goos, '')}"
    output.parent.mkdir(parents=True, exist_ok=True)
    env = {
        **os.environ,
        "CGO_ENABLED": "1" if goos in spec.cgo_systems else "0",
        "GOOS": goos,
        "GOARCH": goarch,
    }
    command = [
        "go", "build", "-trimpath",
        "-tags", ",".join(spec.tags),
        "-ldflags", LDFLAGS.get(goos, DEFAULT_LDFLAGS),
        "-o", str(output),
        spec.package,
    ]
    subprocess.run(command, cwd=ROOT, env=env, check=True)
    return output


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="build the pywails engine binaries")
    parser.add_argument("--os", dest="goos", choices=sorted(set(OS_NAMES.values())), default=OS_NAMES[sys.platform])
    parser.add_argument("--arch", dest="goarch", choices=sorted(set(ARCH_NAMES.values())), default=ARCH_NAMES[platform.machine().lower()])
    parser.add_argument("--out", type=Path, default=ROOT / "dist")
    return parser.parse_args()


def main() -> None:
    args = parse_args()
    subprocess.run(["go", "mod", "tidy"], cwd=ROOT, check=True)
    for spec in BUILDS:
        if args.goos in spec.systems:
            sys.stdout.write(f"{build(spec, args.goos, args.goarch, args.out)}\n")


if __name__ == "__main__":
    main()
