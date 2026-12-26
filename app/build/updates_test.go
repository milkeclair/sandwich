package main

import "testing"

// 独自ビルドで仲介先と異なる更新先を使える
func TestEditionExternal(t *testing.T) {
	acceptConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "https://downloads.example.org/updates/", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2"})
}

// 汎用版に更新設定を混ぜない
func TestEditionDefaultUpdate(t *testing.T) {
	rejectConfig(t, map[string]string{"UPDATE_URL": "https://downloads.example.org/updates/", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2"})
}

// 更新先の指定がなければ仲介先を流用しない
func TestEditionMissingFeed(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2"})
}

// 更新用の公開鍵がなければ拒否する
func TestEditionMissingKey(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "https://downloads.example.org/updates/", "UPDATE_BUILD": "2"})
}

// 版番号がなければ拒否する
func TestEditionMissingVersion(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "https://downloads.example.org/updates/", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab"})
}

// 更新用の公開鍵だけではビルドしない
func TestEditionKeyOnly(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab"})
}

// 暗号化されない更新先を拒否する
func TestEditionHTTP(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "http://downloads.example.org/", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2"})
}

// 認証情報入りの更新先を拒否する
func TestEditionCredential(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "https://" + "a:b" + "@downloads.example.org/", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2"})
}

// 上位ディレクトリを参照する更新先を拒否する
func TestEditionTraversal(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "https://downloads.example.org/../", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2"})
}

// 初期設定と同じホストの更新専用パスでAccessを有効にできる
func TestEditionAccess(t *testing.T) {
	acceptConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "https://desk-1.example.org/updates/", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2", "UPDATE_ACCESS": "1"})
}

// 別ホストではAccessを有効にできない
func TestEditionOtherHost(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "https://downloads.example.org/updates/", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2", "UPDATE_ACCESS": "1"})
}

// 同じホストでも別のパスにAccessを付けない
func TestEditionOtherPath(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "https://desk-1.example.org/", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2", "UPDATE_ACCESS": "1"})
}

// 更新設定なしでAccessだけを指定できない
func TestEditionNoFeed(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_ACCESS": "1"})
}

// Accessの指定ミスで認証なしの更新に戻らない
func TestEditionInvalidAccess(t *testing.T) {
	rejectConfig(t, map[string]string{"EDITION": "private", "DEFAULT_SIGNALING_URL": "https://desk-1.example.org/", "RELEASES_URL": "https://github.com/example/desk-app/releases", "UPDATE_URL": "https://desk-1.example.org/updates/", "UPDATE_PUBLIC_KEY": "abababababababababababababababababababababababababababababababab", "UPDATE_BUILD": "2", "UPDATE_ACCESS": "true"})
}
