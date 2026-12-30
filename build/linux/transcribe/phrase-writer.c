// phrase-writer writes down one phrase with a voice model that transcribe.cpp can read.
//
//   phrase-writer <model file> <language> <threads> < phrase.wav
//
// The standard input is a WAV file of 16-bit samples, 16,000 a second, one channel. The
// text goes to the standard output. internal/dictation/cohere.go is the other side. The
// program of transcribe.cpp itself, transcribe-cli, only reads files, and Pegasus never
// writes a voice to one.

#include "transcribe.h"

#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// A phrase is at most two minutes long, internal/dictation, LongestRecording, and this
// leaves room for the head of the file.
#define LONGEST_INPUT (125 * 16000 * 2)

static uint32_t number_at(const uint8_t * bytes) {
    return bytes[0] | (uint32_t) bytes[1] << 8 | (uint32_t) bytes[2] << 16 | (uint32_t) bytes[3] << 24;
}

// Finds the samples of a WAV file: parts with a name and a size, behind 12 bytes.
static const uint8_t * find_samples(const uint8_t * file, size_t size, size_t * found) {
    size_t at = 12;
    while (at + 8 <= size) {
        const size_t length = number_at(file + at + 4);
        const size_t left   = size - at - 8;
        if (memcmp(file + at, "data", 4) == 0) {
            *found = length < left ? length : left;
            return file + at + 8;
        }
        if (length >= left) {
            break;
        }
        at += 8 + length + length % 2;
    }
    return NULL;
}

// Reads the phrase into sound and returns how many samples it has, 0 when it has none.
static int read_phrase(float * sound) {
    static uint8_t file[LONGEST_INPUT];
    const size_t    size    = fread(file, 1, sizeof(file), stdin);
    size_t          length  = 0;
    const uint8_t * samples = find_samples(file, size, &length);
    if (samples == NULL || length < 2) {
        fprintf(stderr, "invalid phrase of %zu bytes: expected a WAV file with samples\n", size);
        return 0;
    }
    const int count = (int) (length / 2);
    for (int i = 0; i < count; i++) {
        sound[i] = (float) (int16_t) (samples[2 * i] | samples[2 * i + 1] << 8) / 32768.0f;
    }
    return count;
}

static int failed(const char * step, transcribe_status status) {
    fprintf(stderr, "%s: %s\n", step, transcribe_status_string(status));
    return 1;
}

int main(int argc, char ** argv) {
    if (argc != 4 || atoi(argv[3]) < 1) {
        fprintf(stderr, "usage: %s <model file> <language> <threads> < phrase.wav\n", argv[0]);
        return 2;
    }
    static float sound[LONGEST_INPUT / 2];
    const int    count = read_phrase(sound);
    if (count == 0) {
        return 1;
    }
    transcribe_status status = transcribe_init_backends_default();
    if (status != TRANSCRIBE_OK) {
        return failed("load the processor module", status);
    }
    struct transcribe_session_params session_params;
    transcribe_session_params_init(&session_params);
    session_params.n_threads = atoi(argv[3]);
    struct transcribe_session * session = NULL;
    status = transcribe_open(argv[1], NULL, &session_params, &session);
    if (status != TRANSCRIBE_OK) {
        return failed("open the model", status);
    }
    struct transcribe_run_params params;
    transcribe_run_params_init(&params);
    params.language = argv[2];
    status = transcribe_run(session, sound, count, &params);
    if (status == TRANSCRIBE_OK) {
        puts(transcribe_full_text(session));
    }
    transcribe_close(session);
    return status == TRANSCRIBE_OK ? 0 : failed("write the phrase down", status);
}
