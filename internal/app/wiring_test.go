package app

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestBoundServicesHaveDistinctInstances(t *testing.T) {
	seen := map[any]bool{}
	for _, service := range boundServices(dependencies{}) {
		if service.Instance() == nil || seen[service.Instance()] {
			t.Errorf("service %T is nil or bound twice", service.Instance())
		}
		seen[service.Instance()] = true
	}
	if len(seen) == 0 {
		t.Error("boundServices() is empty, want at least the terminal service")
	}
}

func TestTerminalServiceIsStoppedByWails(t *testing.T) {
	var service any = NewTerminalService(nil, nil)
	if _, ok := service.(application.ServiceShutdown); !ok {
		t.Error("TerminalService does not implement application.ServiceShutdown")
	}
}
