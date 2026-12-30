#!/usr/bin/env bash
# Builds whisper-cli of whisper.cpp, a speech engine of the dictation, into the folder
# given as the only argument. The voice model is not in it: the user downloads that.
#
#   build/linux/whisper/build.sh bin/whisper
#
# It needs git, cmake, ninja, a C++ compiler, glslc, the Vulkan headers and the SPIR-V
# headers. WHISPER_CMAKE_FLAGS adds flags for cmake, for headers that are elsewhere, and
# SPEECH_ENGINE_JOBS limits how many files are compiled at once.
set -euo pipefail
# shellcheck source=../speechengine.sh
source "$(dirname "$0")/../speechengine.sh"

# v1.9.6. A commit and not a tag, because a tag can be moved to other code.
commit=96ec4d9823e9d0211944172da35f9f29134af990
open_output "$commit" "$@"
fetch_source https://github.com/ggml-org/whisper.cpp "$commit"

# The graphics card has a file of its own too, so the engine also starts without Vulkan.
# shellcheck disable=SC2086 # The extra flags are several words.
cmake "${portable_flags[@]}" -S "$work/source" -B "$work/build" \
  -DBUILD_SHARED_LIBS=ON -DGGML_BACKEND_DL=ON -DGGML_VULKAN=ON \
  -DWHISPER_BUILD_TESTS=OFF -DWHISPER_BUILD_SERVER=OFF \
  ${WHISPER_CMAKE_FLAGS:-}
cmake --build "$work/build" --target whisper-cli --parallel "${SPEECH_ENGINE_JOBS:-$(nproc)}"

install_libraries
install -s -m 0755 "$work/build/bin/whisper-cli" "$output/whisper-cli"
# Eleven seconds of speech, to measure how fast a computer is.
install -m 0644 "$work/source/samples/jfk.wav" "$output/sample.wav"
install -m 0644 "$work/source/LICENSE" "$output/LICENSE"
echo "$commit" >"$output/VERSION"
