package wailsapi

import (
	"github.com/milkeclair/sandwich/app/internal/application/session"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

type request struct {
	Video       pairing.Video              `json:"video"`
	Exchange    exchange                   `json:"exchange"`
	Description authentication.Description `json:"description"`
	Seq         int                        `json:"seq"`
	Action      string                     `json:"action"`
	Challenge   string                     `json:"challenge"`
	Device      pairing.Device             `json:"device"`
}
type result struct {
	Video      *pairing.Video       `json:"video,omitempty"`
	Retry      *session.RetryPlan   `json:"retry,omitempty"`
	Owned      []signaling.Owned    `json:"owned,omitempty"`
	Proof      authentication.Proof `json:"proof"`
	Ready      bool                 `json:"ready"`
	Compare    bool                 `json:"compare"`
	Code       string               `json:"code"`
	Commitment string               `json:"commitment"`
	Automatic  bool                 `json:"automatic"`
	Seq        int                  `json:"seq"`
	Failed     bool                 `json:"failed"`
	Self       pairing.Device       `json:"self"`
	Devices    []pairing.Entry      `json:"devices"`
	Signature  string               `json:"signature"`
	Known      bool                 `json:"known"`
}
