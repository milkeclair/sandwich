package wailsapi

import (
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
)

const savedGrant = `{"Origin":"https://desk.example.org/","Client":"local","Endpoint":"https://desk.example.org/token","Token":{"access_token":"sample","expiry":"2099-01-01T00:00:00Z"}}`

func TestClosed(t *testing.T) {
	d := NewDevices("https://desk.example.org/")
	d.Close()

	if _, err := d.Read(); !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("設定変更後の端末鍵を利用できました")
	}
}
