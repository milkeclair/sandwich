package consoleagent

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/application/signinagent"
)

func TestVerifyConsentShare(t *testing.T) {
	const approved = "12345678-1234-1234-1234-123456789012"
	for _, test := range []struct {
		name      string
		requested string
		want      error
	}{
		{name: "approved", requested: approved},
		{name: "different share", requested: "12345678-1234-1234-1234-123456789013", want: os.ErrPermission},
	} {
		t.Run(test.name, func(t *testing.T) {
			var request bytes.Buffer
			if err := signinagent.WriteConsentRequest(&request, test.requested); err != nil {
				t.Fatal(err)
			}

			if err := verifyConsentShare(&request, approved); !errors.Is(err, test.want) {
				t.Fatalf("共有IDの照合結果: got %v, want %v", err, test.want)
			}
		})
	}
}
