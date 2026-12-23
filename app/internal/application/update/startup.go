//go:build !android

package update

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"time"
)

const (
	readyLine   = "sandwich-ready"
	launchLimit = 30 * time.Second
)

// Ready は新版の画面から最初の通知が届いたときに旧版へ知らせます。
func Ready() (restarted, resume bool) {
	if os.Getenv("SANDWICH_RESTART") != "1" {
		return false, false
	}

	_ = os.Unsetenv("SANDWICH_RESTART")
	resume = os.Getenv("SANDWICH_RESUME") == "1"
	_ = os.Unsetenv("SANDWICH_RESUME")
	afterExit(os.Getenv("SANDWICH_STAGE"))
	_ = os.Unsetenv("SANDWICH_STAGE")
	_, err := os.Stdout.WriteString(readyLine + "\n")

	return true, err == nil && resume
}

type restart struct {
	path   string
	stage  string
	resume bool
}

func launch(ctx context.Context, options restart) error {
	reader, writer, err := os.Pipe()
	if err != nil {
		return err
	}

	defer func() { _ = reader.Close() }()
	// 旧版が終了しても、起動確認を終えた新版は動き続ける。
	cmd := exec.CommandContext(context.WithoutCancel(ctx), options.path)

	cmd.Env = append(os.Environ(), "SANDWICH_RESTART=1", "SANDWICH_STAGE="+options.stage)
	if options.resume {
		cmd.Env = append(cmd.Env, "SANDWICH_RESUME=1")
	} else {
		cmd.Env = append(cmd.Env, "SANDWICH_RESUME=0")
	}

	cmd.Stdout = writer
	err = cmd.Start()
	_ = writer.Close()

	if err != nil {
		return err
	}

	if started(reader) {
		_ = cmd.Process.Release()

		return nil
	}

	_ = cmd.Process.Kill()
	_ = cmd.Wait()

	return errLaunch
}

func started(reader *os.File) bool {
	// プロセス生成後にも WebView の初期化で失敗する場合がある。
	ready := make(chan bool, 1)
	go func() {
		lines := bufio.NewScanner(reader)
		for lines.Scan() {
			if lines.Text() == readyLine {
				ready <- true

				return
			}
		}

		ready <- false
	}()
	timer := time.NewTimer(launchLimit)
	defer timer.Stop()

	select {
	case ok := <-ready:
		return ok
	case <-timer.C:
		return false
	}
}
