"""Prepare the fixed SDK inputs and compare the staged mk_api with the accepted bytes."""

import argparse
import hashlib
from pathlib import Path
import subprocess


ZLM = "zlmediakit-0629d2ad72cd"
SRTP = "libsrtp-2.8.3"
RELEASE = "https://gitee.com/xxf1ow/autolib-release/releases/download/autolib-release"
REPO = Path(__file__).resolve().parents[2]
RECIPES = REPO / "src/dependencies"
SDK = Path("zlmediakit/0629d2ad72cd")
LINUX_ACCEPTED = "e2b8cc469594764c70031fd493aafa9fc98ceb53"
RELEASE_ACCEPTED = "90a6a736dc439b9a5f76fe6a9632b99c3065bd69"

INPUTS = {
    "linux-x86_64": (
        "5ee67e6f0cb476d31bda767ee7ef11de0669e9219e047dc84937c3bb1b92259d",
        None,
        "lib/libmk_api.so",
        "9f6f6e86cc00bc959ae392b5bae987f9747283d00b5d27980a1b34ccdf20bf9e",
    ),
    "linux-aarch64": (
        "bff78496dc6189bf779f54f9a059d85dd91598eb961747b3a3e5910a98a5e871",
        "5d544220304499f9738cea706593ac0fb7d3cb6c9c53ad0d147a5cf37436ac48",
        "lib/libmk_api.so",
        "bf72908d2a28506957de8f81ab739c8983c19981e5149be47375c39d8d8e4dc9",
    ),
    "darwin-aarch64": (
        "a76c40920be55330f52ecbbbe72e3523aedc73fbd186eb71dcf82650f29a89ef",
        "ed9dac7b77fd9af757dcb6eb8df160fc9e20cf5ea8ad91566ac234eb98493b98",
        "lib/libmk_api.dylib",
        "0a2da5d174f63e9979ed208a30a53599c63b116e5e07ba6274b06ee82b56c152",
    ),
    "windows-x86_64": (
        "11053b577c03f9d50162ca4521f619a3307de6c1980350817a6d3058072b900f",
        "bc68316eb9bdb3af0adedbb437632820e2adf351115f7b67074e4d14355644bc",
        "bin/mk_api.dll",
        "30f4f26499f18f7428ea3c1dd268d3a684df6bf693c1f42d7be8c78193c6686f",
    ),
}


def verify_sha(path, expected):
    actual = hashlib.sha256(path.read_bytes()).hexdigest()
    if actual != expected:
        raise SystemExit(f"SHA256 mismatch for {path}: {actual}")
    print(f"{actual}  {path}", flush=True)


def verify_recipes(base):
    recipe = (RECIPES / SDK / "module.toml").relative_to(REPO).as_posix()
    old = subprocess.check_output(["git", "show", f"{base}:{recipe}"], cwd=REPO)
    if (REPO / recipe).read_bytes() != old.replace(b'\ndepends = ["libsrtp@2.8.3"]', b'\nbuild_depends = ["libsrtp@2.8.3"]', 1):
        raise SystemExit("ZLMediaKit recipe differs from the accepted recipe beyond its dependency field")
    subprocess.run([
        "git", "diff", "--exit-code", base, "--", ".github/ci-tools.json",
        "src/dependencies/zlmediakit/0629d2ad72cd", "src/dependencies/zlmediakit/package.toml",
        "src/dependencies/libsrtp", f":(exclude){recipe}",
    ], cwd=REPO, check=True)


def restore(platform, work, cmake):
    zlm_hash, srtp_hash, binary, binary_hash = INPUTS[platform]
    verify_recipes(LINUX_ACCEPTED if srtp_hash is None else RELEASE_ACCEPTED)
    install = work / "install"
    if any((install / name).exists() for name in ("zlmediakit", "libsrtp")):
        raise SystemExit("SDK migration requires a fresh installation")
    accepted = work / "accepted"
    accepted.mkdir(exist_ok=True)
    if srtp_hash is None:
        archive = accepted / f"{ZLM}-{platform}.tar.gz"
        verify_sha(archive, zlm_hash)
        subprocess.run([cmake, "-E", "tar", "xf", archive, "--", "./libsrtp", "./zlmediakit"], cwd=install, check=True)
    else:
        archives = [(accepted / f"{name}-{platform}.tar.zst", digest)
                    for name, digest in ((ZLM, zlm_hash), (SRTP, srtp_hash))]
        for archive, digest in archives:
            if not archive.exists():
                subprocess.run(["curl", "--fail", "--location", "--retry", "2", "--output", archive,
                                f"{RELEASE}/{archive.name}"], check=True)
            verify_sha(archive, digest)
        for archive, _ in archives:
            subprocess.run([cmake, "-E", "tar", "xf", archive], cwd=install, check=True)

    sdk = install / SDK
    verify_sha(sdk / binary, binary_hash)
    os_name, arch = platform.split("-", 1)
    prefix = (f'set(AUTOLIB_PACKAGE_NAME "zlmediakit")\n'
              f'set(AUTOLIB_PACKAGE_VERSION "0629d2ad72cd")\n'
              f'set(AUTOLIB_OS "{os_name}")\nset(AUTOLIB_ARCH "{arch}")\n').encode()
    adapter = (RECIPES / SDK / "autolib-import.cmake").read_bytes()
    installed = sdk / "autolib-import.cmake"
    if installed.read_bytes() != prefix + b'set(AUTOLIB_DEPENDENCIES "libsrtp@2.8.3")\n' + adapter:
        raise SystemExit(f"Unexpected accepted consumption metadata: {installed}")
    installed.write_bytes(prefix + b'set(AUTOLIB_DEPENDENCIES "")\n' + adapter)


def verify_packaged(platform, work, cmake):
    _, _, binary, binary_hash = INPUTS[platform]
    name = f"{ZLM}-{platform}.tar.zst"
    output = work / "evidence/accepted-sdk"
    output.mkdir(parents=True)
    archive = work / "packaged" / name / name
    subprocess.run([cmake, "-E", "tar", "xf", archive], cwd=output, check=True)
    verify_sha(output / SDK / binary, binary_hash)
    print(hashlib.sha256(archive.read_bytes()).hexdigest(), flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("operation", choices=("restore", "verify"))
    parser.add_argument("platform", choices=INPUTS)
    parser.add_argument("work", type=Path)
    parser.add_argument("cmake")
    args = parser.parse_args()
    operation = restore if args.operation == "restore" else verify_packaged
    operation(args.platform, args.work.resolve(), args.cmake)


if __name__ == "__main__":
    main()
