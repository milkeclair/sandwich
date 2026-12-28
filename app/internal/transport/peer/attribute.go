package peer

import (
	"strings"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

const (
	rdpAttribute    = "a=sandwich-rdp"
	vncAttribute    = "a=sandwich-vnc"
	signInAttribute = "a=sandwich-signin"
)

// OfferPurpose は振り分けだけに使う。復旧の許可にはLink.Answerで署名の照合が必要。
func OfferPurpose(sdp string) authentication.Purpose {
	purpose := authentication.Desktop
	media := false

	for raw := range strings.SplitSeq(sdp, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "m=") {
			media = true
		}

		if !strings.HasPrefix(line, "a=sandwich-") {
			continue
		}

		// メディアごとの指定や重複した指定を別方式の要求と解釈しない。
		if media || purpose != authentication.Desktop {
			return ""
		}

		switch line {
		case rdpAttribute:
			purpose = authentication.RDP
		case vncAttribute:
			purpose = authentication.VNC
		case signInAttribute:
			purpose = authentication.PhysicalSignIn
		default:
			return ""
		}
	}

	if !media && purpose != authentication.Desktop {
		return ""
	}

	return purpose
}

func mark(sdp string, purpose authentication.Purpose) (string, error) {
	const media = "\r\nm="

	head, tail, found := strings.Cut(sdp, media)
	if !found || OfferPurpose(sdp) != authentication.Desktop {
		return "", pairing.ErrKey
	}

	var attribute string

	switch purpose {
	case authentication.RDP:
		attribute = rdpAttribute
	case authentication.VNC:
		attribute = vncAttribute
	case authentication.PhysicalSignIn:
		attribute = signInAttribute
	default:
		return "", pairing.ErrKey
	}

	return head + "\r\n" + attribute + media + tail, nil
}

// Purpose は端末が接続開始時に指定した方式を返す。
func (link *Link) Purpose() authentication.Purpose { return link.recovery.Purpose }
