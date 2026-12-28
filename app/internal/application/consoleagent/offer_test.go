package consoleagent

import "testing"

func TestLaunchOfferRoundTrip(t *testing.T) {
	want := launchOffer{pid: 42, started: 123, pipe: `\\.\pipe\sandwich-console-0123456789abcdef0123456789abcdef`}
	got, err := parseOffer(want.args())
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
		if _, err := parseOffer(args); err == nil {
			t.Fatalf("正しくない起動引数を受け付けた: %v", args)
		}
	}
}
