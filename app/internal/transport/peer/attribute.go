package peer

import (
	"strings"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

const rdpAttribute = "a=sandwich-rdp"

// RDPOffer は振り分けだけに使う。復旧を許可する前にLink.Answerが署名を照合する。
func RDPOffer(sdp string) bool {
	return strings.Contains(sdp, "\r\n"+rdpAttribute+"\r\n")
}

func markRDP(sdp string) (string, error) {
	const media = "\r\nm="
	head, tail, found := strings.Cut(sdp, media)
	if !found || RDPOffer(sdp) {
		return "", pairing.ErrKey
	}
	return head + "\r\n" + rdpAttribute + media + tail, nil
}
