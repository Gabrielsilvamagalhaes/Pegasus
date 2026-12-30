package dictation

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

// recorderGrace is how long a recorder may take to end when it is asked to.
const recorderGrace = 2 * time.Second

// ErrNoRecorder means that no program that can record is installed.
var ErrNoRecorder = errors.New("no program to record with: expected parec or arecord")

// SystemMicrophone records with a program of the system from the microphone that the
// desktop has as its default.
//
//	var microphone dictation.Microphone = dictation.SystemMicrophone{}
type SystemMicrophone struct{}

// recorders write raw samples to the standard output. The first knows the default of
// PulseAudio and PipeWire, the second comes with nearly every desktop.
func recorders() [][]string {
	rate := strconv.Itoa(sampleRate)
	return [][]string{
		{"parec", "--format=s16le", "--rate=" + rate, "--channels=1", "--latency-msec=50"},
		{"arecord", "-q", "-t", "raw", "-f", "S16_LE", "-r", rate, "-c", "1"},
	}
}

// Listen starts to record. Closing the sound ends the recorder.
//
//	sound, err := dictation.SystemMicrophone{}.Listen(ctx)
func (SystemMicrophone) Listen(ctx context.Context) (io.ReadCloser, error) {
	for _, recorder := range recorders() {
		path, err := exec.LookPath(recorder[0])
		if err != nil {
			continue
		}
		return startRecorder(ctx, path, recorder[1:]...)
	}
	return nil, ErrNoRecorder
}

func startRecorder(ctx context.Context, path string, arguments ...string) (io.ReadCloser, error) {
	ctx, stop := context.WithCancel(ctx)
	command := exec.CommandContext(ctx, path, arguments...)
	command.Cancel = func() error { return command.Process.Signal(syscall.SIGTERM) }
	command.WaitDelay = recorderGrace
	// It must not record on when Pegasus is killed.
	command.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	sound, err := command.StdoutPipe()
	if err == nil {
		err = command.Start()
	}
	if err != nil {
		stop()
		return nil, fmt.Errorf("start %s: %w", path, err)
	}
	return &recorderSound{ReadCloser: sound, stop: stop, command: command}, nil
}

// recorderSound is the output of a recorder.
type recorderSound struct {
	io.ReadCloser
	stop    context.CancelFunc
	command *exec.Cmd
}

// Close waits for the recorder, whose exit code after a signal says nothing.
func (r *recorderSound) Close() error {
	r.stop()
	_ = r.command.Wait()
	return nil
}
