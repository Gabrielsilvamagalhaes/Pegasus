package monitoring_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/monitoring"
)

// FakeLinuxServer answers every command with Output.
type FakeLinuxServer struct {
	Output string
	Err    error
	Asked  string
}

func (f *FakeLinuxServer) Exec(_ context.Context, command string) (string, error) {
	f.Asked = command
	return f.Output, f.Err
}

const (
	storageHead = "Filesystem     Type  1024-blocks  Used Available Capacity Mounted on\n"
	debian      = "Welcome!\npegasus-section:system\nLinux 6.1.0-18-amd64 x86_64\n" +
		"pegasus-section:release\nNAME=\"Debian\"\nPRETTY_NAME=\"Debian GNU/Linux 12 (bookworm)\"\n" +
		"pegasus-section:uptime\n3542400.55 1000.00\npegasus-section:load\n0.92 0.81 0.77 1/210 999\n" +
		"pegasus-section:ticks\ncpu  100 10 50 800 40 0 5 5 60 0\ncpu0 50 5 25 400 20 0 3 2 30 0\ncpu1 50 5 25 400 20 0 2 3 30 0\n" +
		"pegasus-section:model\nmodel name\t: AMD EPYC 7543P\n" +
		"pegasus-section:memory\nMemTotal:  8000 kB\nMemFree: 100 kB\nMemAvailable:  3000 kB\nSwapTotal: 2000 kB\nSwapFree: 1500 kB\n" +
		"pegasus-section:storage\n" + storageHead +
		"tmpfs tmpfs 100 1 99 1% /run\n/dev/sdb1 ext4 200 186 14 93% /srv/my files\n/dev/sda1 ext4 80 31 45 41% /\n"
)

func TestRead(t *testing.T) {
	server := &FakeLinuxServer{Output: debian}
	got, err := monitoring.Read(t.Context(), server)
	want := monitoring.Reading{
		System: monitoring.System{
			Name: "Debian GNU/Linux 12 (bookworm)", Kernel: "6.1.0-18-amd64", Architecture: "x86_64", Uptime: 3542400,
		},
		CPU: monitoring.CPU{
			Model: "AMD EPYC 7543P", Cores: 2, Busy: 170, Total: 1010, Load: []string{"0.92", "0.81", "0.77"},
		},
		Memory: monitoring.Memory{Total: 8192000, Available: 3072000, SwapTotal: 2048000, SwapFree: 1536000},
		Filesystems: []monitoring.Filesystem{
			{MountedOn: "/", Device: "/dev/sda1", Type: "ext4", Size: 81920, Used: 31744, Free: 46080},
			{MountedOn: "/srv/my files", Device: "/dev/sdb1", Type: "ext4", Size: 204800, Used: 190464, Free: 14336},
		},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Read() = %+v, %v; want %+v", got, err, want)
	}
	if strings.Contains(server.Asked, "sudo") || strings.Count(server.Asked, "'") != 2 {
		t.Errorf("asked %q, want no sudo and no quote inside the script", server.Asked)
	}
}

func TestStorage(t *testing.T) {
	head, _, _ := strings.Cut(debian, storageHead)
	cases := map[string]struct {
		said    string
		mounts  []string
		failure string
	}{
		"without df":          {"sh: 9: df: not found\n", nil, "sh: 9: df: not found"},
		"nothing printed":     {"", nil, "df"},
		"in a container":      {storageHead + "overlay overlay 80 31 45 41% /\noverlay overlay 80 31 45 41% /x\n", []string{"/"}, ""},
		"without types":       {"Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/sda1 80 31 45 41% /\nnone 5 1 4 1% /tmp\n", []string{"/"}, ""},
		"one mount unread":    {"df: /secret: Permission denied\n" + storageHead + "/dev/sda1 ext4 80 31 45 41% /\n", []string{"/"}, ""},
		"zfs without a slash": {storageHead + "tank/data zfs 80 31 45 41% /tank\n", []string{"/tank"}, ""},
	}
	for name, test := range cases {
		reading, err := monitoring.Read(t.Context(), &FakeLinuxServer{Output: head + test.said})
		var mounts []string
		for _, filesystem := range reading.Filesystems {
			mounts = append(mounts, filesystem.MountedOn)
		}
		if err != nil || !reflect.DeepEqual(mounts, test.mounts) || reading.StorageFailure != test.failure {
			t.Errorf("%s: %q, %q, %v; want %q, %q", name, mounts, reading.StorageFailure, err, test.mounts, test.failure)
		}
	}
}

func TestReadOfAnOldKernelAddsUpWhatIsAvailable(t *testing.T) {
	output := strings.Replace(debian, "MemAvailable:  3000 kB", "Buffers: 20 kB\nCached: 30 kB", 1)
	reading, err := monitoring.Read(t.Context(), &FakeLinuxServer{Output: output})
	if err != nil || reading.Memory.Available != 150*1024 {
		t.Errorf("available = %d, %v; want %d", reading.Memory.Available, err, 150*1024)
	}
}

func TestReadFails(t *testing.T) {
	cases := map[string]monitoring.Failure{
		"": {Kind: monitoring.Unreadable, Said: "uname"},
		"pegasus-section:system\nFreeBSD 14.1-RELEASE amd64\n": {Kind: monitoring.NotLinux, Said: "FreeBSD"},
		"pegasus-section:system\nLinux 6.1 x86_64\n":           {Kind: monitoring.Unreadable, Said: "/proc/stat"},
		strings.Replace(debian, "MemTotal", "Total", 1):        {Kind: monitoring.Unreadable, Said: "/proc/meminfo"},
	}
	for output, want := range cases {
		_, err := monitoring.Read(t.Context(), &FakeLinuxServer{Output: output})
		var failure *monitoring.Failure
		if !errors.As(err, &failure) || *failure != want {
			t.Errorf("Read() of %q = %v, want %v", output, err, &want)
		}
	}
	lost := errors.New("lost")
	if _, err := monitoring.Read(t.Context(), &FakeLinuxServer{Err: lost}); !errors.Is(err, lost) {
		t.Errorf("Read() error = %v, want %v", err, lost)
	}
}
