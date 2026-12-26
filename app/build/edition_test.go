package main

import "testing"

func configError(settings map[string]string) error {
	return checkEdition(func(name string) (string, bool) { value, found := settings[name]; return value, found })
}

func acceptConfig(t *testing.T, settings map[string]string) {
	t.Helper()

	if err := configError(settings); err != nil {
		t.Fatal(err)
	}
}

func rejectConfig(t *testing.T, settings map[string]string) {
	t.Helper()

	if configError(settings) == nil {
		t.Fatal("不正な設定を受理した")
	}
}

// 汎用版は設定不要
func TestEditionGeneric(t *testing.T) { acceptConfig(t, map[string]string{}) }

// 汎用版への仲介先の混入を拒否
func TestEditionMixed(t *testing.T) {
	rejectConfig(t, map[string]string{"DEFAULT_SIGNALING_URL": "https://desk-1.example.org/"})
}

// 専用版の仲介先と配布先を受理
func TestEditionPrivate(t *testing.T) {
	acceptConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases"})
}

// 専用版で仲介先が未設定なら拒否
func TestEditionMissingRoot(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "", "RELEASES_URL": "https://github.com/example/desk-app/releases"})
}

// ルートだけのホスト名を拒否
func TestEditionDot(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://./", "RELEASES_URL": "https://github.com/example/desk-app/releases"})
}

// 空のラベルを拒否
func TestEditionEmptyLabel(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk..example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases"})
}

// ハイフンで終わるラベルを拒否
func TestEditionHyphen(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases"})
}

// 64文字のラベルを拒否
func TestEditionLength(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases"})
}

// GitHub と異なるホストの配布先を拒否
func TestEditionFork(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://githubXcom/example/app/releases"})
}

// 無効なIPv4アドレスを拒否
func TestEditionAddress(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://999.999.999.999/", "RELEASES_URL": "https://github.com/example/desk-app/releases"})
}

// ホスト名が別のIPアドレス表記に変換される指定を拒否
func TestEditionShortAddress(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://127.1/", "RELEASES_URL": "https://github.com/example/desk-app/releases"})
}

func TestBuildFlags(t *testing.T) {
	t.Setenv(updateKey, "https://downloads.example.org/updates/")
	t.Setenv(keyName, "demo")
	t.Setenv(versionKey, "2")
	t.Setenv(accessKey, "")

	expected := "-X " + updatePackage + ".origin=https://downloads.example.org/updates/ -X " + updatePackage + ".publicKey=demo -X " + updatePackage + ".version=2"
	if updateFlags() != expected {
		t.Fatal("ビルド引数が指定と異なる")
	}
}
