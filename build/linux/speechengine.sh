# shellcheck shell=bash
# Steps that the build scripts of the speech engines share. It is sourced, not run:
# build/linux/whisper/build.sh and build/linux/transcribe/build.sh.

# One file for each generation of processors, loaded where it works. So an engine does not
# need the processor it was built on.
# shellcheck disable=SC2034 # The build scripts use it.
portable_flags=(
  -G Ninja -DCMAKE_BUILD_TYPE=Release -DCMAKE_BUILD_WITH_INSTALL_RPATH=ON "-DCMAKE_INSTALL_RPATH=\$ORIGIN"
  -DGGML_NATIVE=OFF -DGGML_CPU_ALL_VARIANTS=ON -DGGML_OPENMP=OFF
)

# open_output <version> <arguments of the script...> sets output to the folder that the
# script was given, and ends the script when that version is in it already.
open_output() {
  local version=$1
  shift
  if [ $# -ne 1 ]; then
    echo "usage: $0 <output folder>; got $# arguments" >&2
    exit 1
  fi
  mkdir -p "$1"
  output=$(cd "$1" && pwd)
  if [ "$(cat "$output/VERSION" 2>/dev/null)" = "$version" ]; then
    echo "$version is in $output already"
    exit 0
  fi
  # The folder is emptied by install_libraries: a wrong argument must not cost anything else.
  if [ ! -e "$output/VERSION" ] && [ -n "$(ls -A "$output")" ]; then
    echo "$output has other files: expected an empty folder or an earlier build" >&2
    exit 1
  fi
}

# fetch_source <repository> <commit> sets work to a folder that goes with the script, and
# brings the code to its folder "source".
fetch_source() {
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  git init -q "$work/source"
  git -C "$work/source" fetch -q --depth 1 "$1" "$2"
  git -C "$work/source" checkout -q FETCH_HEAD
}

# install_libraries empties the output and copies the libraries that were built. One is
# found by its short name, which is a link in the build folder.
install_libraries() {
  find "$output" -mindepth 1 -delete
  find "$work/build" -name 'lib*.so*' | while read -r library; do
    name=$(objdump -p "$library" | awk '$1 == "SONAME" { print $2 }')
    install -m 0644 "$(readlink -f "$library")" "$output/${name:-$(basename "$library")}"
  done
  strip --strip-unneeded "$output"/*.so*
}
