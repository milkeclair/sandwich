package winconsole

import "testing"

func TestPhysicalSignInPipeHasSeparateLocalNamespace(t *testing.T) {
	const nonce = "0123456789abcdef0123456789abcdef"
	if !validPipePath(signInPipePrefix+nonce, signInPipePrefix) || IsLocalConsolePipePath(signInPipePrefix+nonce) ||
		validPipePath(pipePrefix+nonce, signInPipePrefix) || validPipePath(`\\host\pipe\sandwich-signin-`+nonce, signInPipePrefix) {
		t.Fatal("物理サインインのパイプと通常・遠隔のパイプを区別できない")
	}
}

func TestLocalPipePath(t *testing.T) {
	const nonce = "0123456789abcdef0123456789abcdef"
	if !IsLocalConsolePipePath(pipePrefix + nonce) {
		t.Fatal("生成したローカルパスを拒否した")
	}

	for _, path := range []string{
		`\\other-host\pipe\sandwich-console-` + nonce,
		pipePrefix + nonce + `\extra`,
		pipePrefix + nonce[:15],
		pipePrefix + "z" + nonce[1:],
	} {
		if IsLocalConsolePipePath(path) {
			t.Fatalf("指定した名前空間以外のパイプを許可した: %q", path)
		}
	}
}
