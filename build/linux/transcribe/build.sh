#!/usr/bin/env bash
# Builds phrase-writer with transcribe.cpp, a speech engine of the dictation, into the
# folder given as the only argument. The voice model is not in it: the user downloads that.
#
#   build/linux/transcribe/build.sh bin/transcribe
#
# It needs git, cmake, ninja and a C++ compiler. SPEECH_ENGINE_JOBS limits how many files
# are compiled at once.
set -euo pipefail
# shellcheck source=../speechengine.sh
source "$(dirname "$0")/../speechengine.sh"

# v0.6.0. A commit and not a tag, because a tag can be moved to other code.
commit=fcdf11ce393741db1bf7a84c9d3b6d74c6684866
program=$(cd "$(dirname "$0")" && pwd)/phrase-writer.c
version="$commit $(sha256sum "$program" | cut -d ' ' -f 1)"
open_output "$version" "$@"
fetch_source https://github.com/handy-computer/transcribe.cpp "$commit"

cmake "${portable_flags[@]}" -S "$work/source" -B "$work/build" \
  -DTRANSCRIBE_BUILD_SHARED=ON -DTRANSCRIBE_GGML_BACKEND_DL=ON \
  -DTRANSCRIBE_BUILD_TESTS=OFF -DTRANSCRIBE_BUILD_EXAMPLES=OFF
cmake --build "$work/build" --parallel "${SPEECH_ENGINE_JOBS:-$(nproc)}"

install_libraries
library=$(find "$output" -name 'libtranscribe.so*' -printf '%f\n')
"${CC:-cc}" -O2 -Wall -Wextra -s -I"$work/source/include" "$program" -o "$output/phrase-writer" \
  -L"$output" "-l:$library" "-Wl,-rpath,\$ORIGIN" -Wl,--allow-shlib-undefined
# Eleven seconds of speech, to measure how fast a computer is.
install -m 0644 "$work/source/samples/jfk.wav" "$output/sample.wav"
install -m 0644 "$work/source/LICENSE" "$output/LICENSE"
install -m 0644 "$work/source/THIRD-PARTY-LICENSES.md" "$output/THIRD-PARTY-LICENSES.md"
echo "$version" >"$output/VERSION"
