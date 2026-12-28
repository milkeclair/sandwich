package main

import "testing"

const testKey = "abababababababababababababababababababababababababababababababab"

func configError(settings map[string]string) error {
	return checkEdition(func(name string) (string, bool) { value, found := settings[name]; return value, found })
}

func TestDevelopmentBuild(t *testing.T) {
	if err := configError(nil); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseBuild(t *testing.T) {
	if err := configError(map[string]string{keyName: testKey, versionKey: "v1.2.3"}); err != nil {
		t.Fatal(err)
	}
}

func TestMissingVersion(t *testing.T) {
	if configError(map[string]string{keyName: testKey}) == nil {
		t.Fatal("版番号がありません")
	}
}

func TestMissingKey(t *testing.T) {
	if configError(map[string]string{versionKey: "v1.2.3"}) == nil {
		t.Fatal("公開鍵がありません")
	}
}

func TestReleaseEndpoint(t *testing.T) {
	if configError(map[string]string{"DEFAULT_SIGNALING_URL": "https://example.org/"}) == nil {
		t.Fatal("仲介先が含まれています")
	}
}

func TestReleaseOrigin(t *testing.T) {
	if configError(map[string]string{keyName: testKey, versionKey: "v1.2.3", "UPDATE_URL": "https://example.org/"}) == nil {
		t.Fatal("別の配布先が指定されています")
	}
}

func TestBuildFlags(t *testing.T) {
	t.Setenv(keyName, testKey)
	t.Setenv(versionKey, "v1.2.3")

	expected := "-X " + updatePackage + ".publicKey=" + testKey + " -X " + updatePackage + ".version=v1.2.3"
	if updateFlags() != expected {
		t.Fatal("署名検証の設定が異なります")
	}
}
