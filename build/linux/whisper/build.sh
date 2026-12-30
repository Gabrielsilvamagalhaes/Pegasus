#!/usr/bin/env bash
# Builds the speech engine of the dictation, whisper-cli of whisper.cpp, into the folder
# given as the only argument. The voice model is not in it: the user downloads that.
#
#   build/linux/whisper/build.sh bin/whisper
#
# It needs git, cmake, ninja, a C++ compiler, glslc, the Vulkan headers and the SPIR-V
# headers. WHISPER_CMAKE_FLAGS adds flags for cmake, for headers that are elsewhere, and
# WHISPER_BUILD_JOBS limits how many files are compiled at once.
set -euo pipefail

# v1.9.6. A commit and not a tag, because a tag can be moved to other code.
commit=96ec4d9823e9d0211944172da35f9f29134af990
repository=https://github.com/ggml-org/whisper.cpp

if [ $# -ne 1 ]; then
  echo "usage: $0 <output folder>; got $# arguments" >&2
  exit 1
fi
mkdir -p "$1"
output=$(cd "$1" && pwd)
if [ "$(cat "$output/VERSION" 2>/dev/null)" = "$commit" ]; then
  echo "whisper.cpp $commit is in $output already"
  exit 0
fi
# The folder is emptied below: a wrong argument must not cost anything else.
if [ ! -e "$output/VERSION" ] && [ -n "$(ls -A "$output")" ]; then
  echo "$output has other files: expected an empty folder or an earlier build" >&2
  exit 1
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git init -q "$work/source"
git -C "$work/source" fetch -q --depth 1 "$repository" "$commit"
git -C "$work/source" checkout -q FETCH_HEAD

# Each backend is a file of its own that is loaded where it works: one for the graphics
# card, and one for each generation of processors. So the engine also starts without
# Vulkan, and does not need the processor it was built on.
# shellcheck disable=SC2086 # The extra flags are several words.
cmake -G Ninja -S "$work/source" -B "$work/build" \
  -DCMAKE_BUILD_TYPE=Release -DBUILD_SHARED_LIBS=ON \
  -DCMAKE_BUILD_WITH_INSTALL_RPATH=ON "-DCMAKE_INSTALL_RPATH=\$ORIGIN" \
  -DGGML_BACKEND_DL=ON -DGGML_NATIVE=OFF -DGGML_CPU_ALL_VARIANTS=ON -DGGML_OPENMP=OFF \
  -DGGML_VULKAN=ON -DWHISPER_BUILD_TESTS=OFF -DWHISPER_BUILD_SERVER=OFF \
  ${WHISPER_CMAKE_FLAGS:-}
cmake --build "$work/build" --target whisper-cli --parallel "${WHISPER_BUILD_JOBS:-$(nproc)}"

find "$output" -mindepth 1 -delete
# A library is found by its short name, which is a link in the build folder.
find "$work/build/bin" -name 'lib*.so*' | while read -r library; do
  name=$(objdump -p "$library" | awk '$1 == "SONAME" { print $2 }')
  install -m 0644 "$(readlink -f "$library")" "$output/${name:-$(basename "$library")}"
done
install -m 0755 "$work/build/bin/whisper-cli" "$output/whisper-cli"
strip --strip-unneeded "$output"/*.so* "$output/whisper-cli"
# Eleven seconds of speech, to measure how fast a computer is.
install -m 0644 "$work/source/samples/jfk.wav" "$output/sample.wav"
install -m 0644 "$work/source/LICENSE" "$output/LICENSE"
echo "$commit" >"$output/VERSION"
