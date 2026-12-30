package dictation

import (
	"encoding/binary"
	"math"
	"testing"
	"time"
)

// tone returns samples of a wave whose peak is amplitude, from 0 to 1.
func tone(amplitude float64, length time.Duration) []byte {
	samples := []byte{}
	for i := range int(length.Seconds() * sampleRate) {
		sample := int16(amplitude * 32767 * math.Sin(float64(i)*2*math.Pi/40))
		samples = binary.LittleEndian.AppendUint16(samples, uint16(sample))
	}
	return samples
}

func TestTheLoudnessIsTheOneOfTheWave(t *testing.T) {
	for _, c := range []struct{ amplitude, loudness, level float64 }{
		{0, 0, 0}, {0.002, 0, 0}, {0.1, 0.0707, 0.767}, {1, 0.707, 1},
	} {
		got := loudness(tone(c.amplitude, time.Second/20))
		if math.Abs(got-c.loudness) > 0.002 {
			t.Errorf("loudness of a tone of %v = %v, want %v", c.amplitude, got, c.loudness)
		}
		if level := levelOf(got); math.Abs(level-c.level) > 0.01 {
			t.Errorf("levelOf(%v) = %v, want %v", got, level, c.level)
		}
	}
	if got := loudness(nil); got != 0 {
		t.Errorf("loudness(nil) = %v, want 0", got)
	}
}

func TestOneLoudMomentIsSpeech(t *testing.T) {
	quiet := tone(0.001, time.Second)
	if hasSpeech(quiet) {
		t.Error("hasSpeech() of a quiet room = true")
	}
	if !hasSpeech(append(quiet, tone(0.05, time.Second/10)...)) {
		t.Error("hasSpeech() with a voice at the end = false")
	}
}

func TestAWaveFileSaysWhatIsInIt(t *testing.T) {
	samples := tone(0.1, time.Second)
	file := waveOf(samples)
	number := func(at int) int { return int(binary.LittleEndian.Uint32(file[at:])) }
	if string(file[:4]) != "RIFF" || string(file[8:16]) != "WAVEfmt " || string(file[36:40]) != "data" {
		t.Errorf("header = %q", file[:waveHeader])
	}
	if number(4) != len(file)-8 || number(24) != sampleRate || number(28) != bytesPerSecond || number(40) != len(samples) {
		t.Errorf("sizes = %d, %d, %d, %d", number(4), number(24), number(28), number(40))
	}
	if got := durationOf(samples); got != time.Second {
		t.Errorf("durationOf() = %s, want 1s", got)
	}
}
