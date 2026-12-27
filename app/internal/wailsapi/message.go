package wailsapi

import (
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

type envelope struct {
	Seq    int    `json:"seq"`
	Action string `json:"action"`
}

type parameters struct {
	Nickname    *string                    `json:"nickname"`
	Video       pairing.Video              `json:"video"`
	Description authentication.Description `json:"description"`
	Challenge   string                     `json:"challenge"`
}

type request struct {
	envelope
	parameters
	Device   pairing.Device `json:"device"`
	Exchange exchange       `json:"exchange"`
}

type mediaReply struct {
	Video *pairing.Video     `json:"video,omitempty"`
	Retry *session.RetryPlan `json:"retry,omitempty"`
	Owned []signaling.Owned  `json:"owned,omitempty"`
}

type proofReply struct {
	Proof      authentication.Proof `json:"proof"`
	Ready      bool                 `json:"ready"`
	Compare    bool                 `json:"compare"`
	Code       string               `json:"code"`
	Commitment string               `json:"commitment"`
	Signature  string               `json:"signature"`
}

type deviceReply struct {
	Nickname  string          `json:"nickname,omitempty"`
	Automatic bool            `json:"automatic"`
	Self      pairing.Device  `json:"self"`
	Devices   []pairing.Entry `json:"devices"`
	Known     bool            `json:"known"`
}

type result struct {
	mediaReply
	proofReply
	deviceReply
	Seq    int  `json:"seq"`
	Failed bool `json:"failed"`
}
