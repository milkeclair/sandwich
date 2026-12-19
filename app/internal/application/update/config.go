package update

var (
	origin       string
	accessOrigin string
	publicKey    string
	version      string
)

// Configured はビルド時に固定した更新先だけを使用します。
func Configured() Feed {
	if origin == "" || publicKey == "" || version == "" {
		return Feed{}
	}
	return Feed{URL: origin, accessOrigin: accessOrigin, Key: publicKey, Build: version}
}
