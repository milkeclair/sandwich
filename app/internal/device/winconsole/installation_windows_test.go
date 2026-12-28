//go:build windows && amd64

package winconsole

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestConsoleInstallDescriptor(t *testing.T) {
	for _, sample := range []struct {
		sddl string
		want bool
	}{
		{"O:BAG:BAD:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;GRGX;;;BU)", true},
		{"O:BUG:BAD:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;GRGX;;;BU)", false},
		{"O:BAG:BAD:P(A;;FA;;;SY)(A;;GW;;;BU)", false},
		{"O:BAG:BAD:P(A;;FA;;;SY)(A;;WD;;;WD)", false},
		{"O:BAG:BA", false},
	} {
		descriptor, err := windows.SecurityDescriptorFromString(sample.sddl)
		if err != nil {
			t.Fatalf("SDDL %s: %v", sample.sddl, err)
		}

		if got := protectedDescriptor(descriptor); got != sample.want {
			t.Errorf("SDDL %s: %t, want %t", sample.sddl, got, sample.want)
		}
	}
}

func TestConsoleInstallRejectsOtherImagePaths(t *testing.T) {
	const installed = `C:\Program Files\Sandwich\Sandwich.exe`
	if !sameLocalImage(installed, `\\?\C:\Program Files\Sandwich\sandwich.exe`) {
		t.Fatal("保護された設置先の実体を拒否した")
	}

	for _, other := range []string{
		`C:\Users\Public\Sandwich.exe`,
		`\\server\Sandwich\Sandwich.exe`,
		`\\?\UNC\server\Sandwich\Sandwich.exe`,
		`Sandwich.exe`,
	} {
		if sameLocalImage(installed, other) {
			t.Errorf("設置先以外を受け付けた: %q", other)
		}
	}
}
