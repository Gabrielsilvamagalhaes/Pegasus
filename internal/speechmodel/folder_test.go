package speechmodel_test

import (
	"errors"
	"maps"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/speechmodel"
)

func TestAModelThatDoesNotFitOnTheDiskIsRefused(t *testing.T) {
	folder, huge := speechmodel.NewFolder(t.TempDir()), modelOf("huge")
	huge.Size = 1 << 60
	var full *speechmodel.NoSpaceError
	if err := folder.CheckSpace(huge); !errors.As(err, &full) || full.Needed != huge.Size || full.Free <= 0 {
		t.Errorf("CheckSpace() = %v, want a NoSpaceError", err)
	}
	if err := folder.CheckSpace(modelOf("small")); err != nil {
		t.Errorf("CheckSpace() of a small model = %v", err)
	}
}

func TestARelativeFolderIsRefused(t *testing.T) {
	if err := speechmodel.NewFolder("models").CheckSpace(modelOf("one")); err == nil {
		t.Error("CheckSpace() in a relative folder = nil, want an error")
	}
}

func TestFailuresTellTheirSizes(t *testing.T) {
	dropped := &speechmodel.DroppedError{Received: 212_400_000, Reason: errUnplugged}
	if got := dropped.FailureParams(); !maps.Equal(got, map[string]string{"received": "212"}) {
		t.Errorf("DroppedError.FailureParams() = %v", got)
	}
	full := &speechmodel.NoSpaceError{Needed: 574_041_195, Free: 310_000_000}
	if got := full.FailureParams(); !maps.Equal(got, map[string]string{"needed": "574", "free": "310"}) {
		t.Errorf("NoSpaceError.FailureParams() = %v", got)
	}
}
