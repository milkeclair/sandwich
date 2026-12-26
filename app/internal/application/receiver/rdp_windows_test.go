//go:build windows

package receiver

import (
	"path/filepath"
	"testing"
)

func TestRDPSessionReception(t *testing.T) {
	var host Host
	file := filepath.Join(t.TempDir(), "endpoint")
	host.Configure(Config{File: file, Origin: origin, RDPSession: true})
	defer host.Close()

	router := host.Signals
	if router.Recovery == nil || router.Recovery.Offer == nil || router.Recovery.Serve == nil {
		t.Fatal("標準 RDP の受付が設定されていません")
	}
	if router.Start != nil || router.Answer != nil {
		t.Fatal("標準 RDP 受付から通常共有を開始できます")
	}

	host.Configure(Config{File: file, Origin: origin})
	router = host.Signals
	if router.Recovery != nil || router.Start == nil || router.Answer == nil {
		t.Fatal("通常起動で通常共有に戻りません")
	}
}
