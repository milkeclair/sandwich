//go:build cgo && (windows || (linux && !android && integration))

package wailsapi

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

const testStandby = "SANDWICH_TEST_STANDBY"

type standbyProcess struct {
	cmd    *exec.Cmd
	resume io.WriteCloser
	output io.ReadCloser
}

func TestStandbyProcess(t *testing.T) {
	if origin := os.Getenv(testStandby); origin != "" {
		checkWithdrawal(t, origin)

		return
	}

	origin, _ := testRegistration(t)
	desktop, viewer := grantDesktop(t, origin)
	child := startStandby(t, origin)

	// 時間待ちでは子プロセスが受付を始める前に許可を取り消すことがある。
	var ready [1]byte
	if _, err := io.ReadFull(child.output, ready[:]); err != nil || ready[0] != 1 {
		t.Fatal("復旧受付を開始できません", err)
	}

	if err := desktop.profile.store.SetRecovery(t.Context(), pairing.Grants{Sealed: desktop.profile.sealed, Previous: []pairing.Device{viewer}, Selected: nil}); err != nil {
		t.Fatal(err)
	}

	child.finish(t)
}

func startStandby(t *testing.T, origin string) standbyProcess {
	t.Helper()

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestStandbyProcess$")
	cmd.Env = append(os.Environ(), testStandby+"="+origin)
	cmd.Stderr = os.Stderr
	t.Cleanup(func() {
		cancel()

		if cmd.Process != nil && cmd.ProcessState == nil {
			_ = cmd.Wait()
		}
	})

	return launchStandby(t, cmd)
}

func launchStandby(t *testing.T, cmd *exec.Cmd) standbyProcess {
	t.Helper()

	resume, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}

	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	return standbyProcess{cmd: cmd, resume: resume, output: output}
}

func (child standbyProcess) finish(t *testing.T) {
	t.Helper()

	if err := child.resume.Close(); err != nil {
		t.Fatal(err)
	}

	log, err := io.ReadAll(child.output)
	if err != nil {
		t.Fatal(err)
	}

	if err := child.cmd.Wait(); err != nil {
		t.Fatalf("復旧受付に許可の撤回が反映されません: %v %s", err, log)
	}
}

func grantDesktop(t *testing.T, origin string) (*Devices, pairing.Device) {
	t.Helper()
	desktop := NewDevices(origin)
	t.Cleanup(desktop.Close)
	ctx := t.Context()

	if err := desktop.load(ctx, existingOnly); err != nil {
		t.Fatal(err)
	}

	viewer := pairing.FromKey(make([]byte, 32))
	viewer.Binding = testBinding
	store := desktop.profile.store

	if err := store.Register(ctx, viewer); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(ctx, pairing.Approval{Device: viewer, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetRecovery(ctx, pairing.Grants{Sealed: desktop.profile.sealed, Previous: nil, Selected: []pairing.Device{viewer}}); err != nil {
		t.Fatal(err)
	}

	return desktop, viewer
}

func checkWithdrawal(t *testing.T, origin string) {
	t.Helper()
	ctx := t.Context()

	host, err := OpenStandby(ctx, origin, filepath.Join(t.TempDir(), "receiving-stopped"))
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()

	receiver, err := host.Standby(ctx)
	if err != nil || receiver == nil {
		t.Fatal(err)
	}

	if _, err := receiver.Sign(ctx, sampleNonce); err != nil {
		t.Fatal(err)
	}

	if _, signature, err := host.SignHost(ctx, receiver.Device.ID, sampleNonce); err != nil || signature == "" {
		t.Fatal("撤回前の確認要求に署名できません", err)
	}

	if _, err := os.Stdout.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}

	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}

	if _, signature, err := host.SignHost(ctx, receiver.Device.ID, viewerNonce); !errors.Is(err, pairing.ErrKey) || signature != "" {
		t.Fatal("最後の復旧許可を撤回した後に受付へ署名しました", err)
	}
}
