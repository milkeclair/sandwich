package winconsole

import "testing"

func TestLaunchOfferRoundTrip(t *testing.T) {
	want := PipeLaunch{PID: 42, Started: 123, Path: `\\.\pipe\sandwich-console-0123456789abcdef0123456789abcdef`}

	got, err := ParseConsoleLaunch(want.Args())
	if err != nil || got != want {
		t.Fatalf("起動情報が一致しない: %+v, %v", got, err)
	}
}

func TestRejectInvalidLaunchOffer(t *testing.T) {
	const path = `\\.\pipe\sandwich-console-0123456789abcdef0123456789abcdef`
	for _, args := range [][]string{
		{"42", "123"},
		{"0", "123", path},
		{"4294967296", "123", path},
		{"42", "0", path},
		{"42", "123", `\\remote\pipe\sandwich-console-0123456789abcdef0123456789abcdef`},
		{"42", "123", path, "extra"},
	} {
		if _, err := ParseConsoleLaunch(args); err == nil {
			t.Fatalf("正しくない起動引数を受け付けた: %v", args)
		}
	}
}

func TestPhysicalSignInLaunchUsesOnlyItsPipe(t *testing.T) {
	const nonce = "0123456789abcdef0123456789abcdef"

	want := PipeLaunch{PID: 10, Started: 1234, Path: signInPipePrefix + nonce}
	if got, err := ParsePhysicalSignInLaunch(want.Args()); err != nil || got != want {
		t.Fatalf("物理サインインの起動情報が一致しない: %+v, %v", got, err)
	}

	if _, err := ParseConsoleLaunch(want.Args()); err == nil {
		t.Fatal("物理サインインのパイプを通常の管理操作に使った")
	}

	want.Path = pipePrefix + nonce
	if _, err := ParsePhysicalSignInLaunch(want.Args()); err == nil {
		t.Fatal("通常の管理操作のパイプを物理サインインに使った")
	}
}

func TestPhysicalConsentLaunchRequiresSeparateScope(t *testing.T) {
	const nonce = "0123456789abcdef0123456789abcdef"

	want := ConsentLaunch{
		Logon: PhysicalLogon{Session: 4, Started: 1234},
		Pipe:  PipeLaunch{PID: 10, Started: 42, Path: consentPipePrefix + nonce},
	}
	if got, err := ParsePhysicalConsentLaunch(want.Args()); err != nil || got != want {
		t.Fatalf("UAC capture launch did not match: %+v, %v", got, err)
	}

	if _, err := ParsePhysicalSignInLaunch(want.Pipe.Args()); err == nil {
		t.Fatal("consent pipe was accepted for pre-login capture")
	}

	want.Pipe.Path = signInPipePrefix + nonce
	if _, err := ParsePhysicalConsentLaunch(want.Args()); err == nil {
		t.Fatal("pre-login pipe was accepted for consent capture")
	}

	want.Pipe.Path = consentPipePrefix + nonce

	want.Logon.Started = 0
	if _, err := ParsePhysicalConsentLaunch(want.Args()); err == nil {
		t.Fatal("consent launch was accepted without a specific logon")
	}
}
