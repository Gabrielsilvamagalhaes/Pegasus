package dictation

import (
	"encoding/binary"
	"math"
	"time"
)

// The sound is what whisper.cpp works with: one channel of 16-bit samples.
const (
	sampleRate     = 16_000
	bytesPerSample = 2
	bytesPerSecond = sampleRate * bytesPerSample
	// chunkBytes is a twentieth of a second, the pace of the animation.
	chunkBytes = bytesPerSecond / 20
	// speechLoudness is above what a quiet room gives and far below a voice: with a
	// laptop, a room measured 0.0004 and a voice 0.05.
	speechLoudness = 0.002
	// fullLoudness is a loud voice near the microphone.
	fullLoudness = 0.12
	waveHeader   = 44
)

// loudness returns the root mean square of samples, from 0 to 1.
func loudness(samples []byte) float64 {
	count := len(samples) / bytesPerSample
	if count == 0 {
		return 0
	}
	sum := 0.0
	for i := range count {
		sample := float64(int16(binary.LittleEndian.Uint16(samples[i*bytesPerSample:]))) / 32768
		sum += sample * sample
	}
	return math.Sqrt(sum / float64(count))
}

// levelOf turns a loudness into the height of the animation, from 0 to 1. The root
// makes a normal voice clearly visible.
func levelOf(loudness float64) float64 {
	if loudness < speechLoudness {
		return 0
	}
	return math.Min(1, math.Sqrt(loudness/fullLoudness))
}

// hasSpeech tells whether any moment of samples is louder than a quiet room.
func hasSpeech(samples []byte) bool {
	for start := 0; start < len(samples); start += chunkBytes {
		if loudness(samples[start:min(start+chunkBytes, len(samples))]) >= speechLoudness {
			return true
		}
	}
	return false
}

func durationOf(samples []byte) time.Duration {
	return time.Duration(len(samples)) * time.Second / bytesPerSecond
}

// waveOf returns samples as a WAV file.
func waveOf(samples []byte) []byte {
	size := uint32(len(samples))
	file := make([]byte, 0, waveHeader+len(samples))
	file = append(file, "RIFF"...)
	file = binary.LittleEndian.AppendUint32(file, waveHeader-8+size)
	file = append(file, "WAVEfmt "...)
	file = binary.LittleEndian.AppendUint32(file, 16)
	file = binary.LittleEndian.AppendUint16(file, 1) // Not compressed.
	file = binary.LittleEndian.AppendUint16(file, 1) // One channel.
	file = binary.LittleEndian.AppendUint32(file, sampleRate)
	file = binary.LittleEndian.AppendUint32(file, bytesPerSecond)
	file = binary.LittleEndian.AppendUint16(file, bytesPerSample)
	file = binary.LittleEndian.AppendUint16(file, 8*bytesPerSample)
	file = append(file, "data"...)
	file = binary.LittleEndian.AppendUint32(file, size)
	return append(file, samples...)
}
