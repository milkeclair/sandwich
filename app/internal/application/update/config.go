package update

const Releases = "https://github.com/milkeclair/sandwich/releases"

var (
	publicKey string
	version   string
)

// Configured は公開鍵と版番号を持つリリースビルドでだけ更新を有効にします。
func Configured() Feed {
	return Feed{Key: publicKey, Build: version}
}

func (f Feed) Enabled() bool {
	return f.Key != "" && f.Build != "" && asset(target()) != ""
}
