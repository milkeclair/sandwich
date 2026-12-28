package version

import "testing"

func TestZero(t *testing.T) {
	if Code("v0.0.0") != 1 {
		t.Fatal("Android の最初の版は 1")
	}
}
func TestDoubleDigits(t *testing.T) {
	if Code("v0.10.0") <= Code("v0.9.999") {
		t.Fatal("2桁の版を比較できません")
	}
}
func TestMajor(t *testing.T) {
	if Code("v1.0.0") <= Code("v0.999.999") {
		t.Fatal("メジャー更新の順序が逆です")
	}
}
func TestLeadingZero(t *testing.T) {
	if Code("v1.02.3") != 0 {
		t.Fatal("先頭の余分なゼロ")
	}
}
func TestOverflow(t *testing.T) {
	if Code("v0.0.1000") != 0 {
		t.Fatal("次の版と重複します")
	}
}
func TestLegacy(t *testing.T) {
	if Code("123") != 0 {
		t.Fatal("旧番号")
	}
}
func TestPrerelease(t *testing.T) {
	if Code("v1.2.3-beta") != 0 {
		t.Fatal("先行版")
	}
}
func TestPrefix(t *testing.T) {
	if Code("1.2.3") != 0 {
		t.Fatal("接頭辞がありません")
	}
}
