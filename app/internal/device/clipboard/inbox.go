package clipboard

// Inbox は受信した文章だけを書き込み、端末のクリップボードには問い合わせない。
type Inbox func(string) bool

func (Inbox) Text() (string, bool) { return "", false }

func (write Inbox) SetText(value string) bool { return write(value) }
