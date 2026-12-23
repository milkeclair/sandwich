package viewer

import (
	"encoding/json"
	"strconv"
	"sync"

	"github.com/pion/webrtc/v4"
)

func (call *stream) stats(request uint64) {
	raw, err := json.Marshal(call.reports())
	if err != nil {
		raw = []byte("{}")
	}

	call.emit(event{Kind: "stats", Request: request, Value: string(raw)})
}

type frameCounts struct {
	ssrc     webrtc.SSRC
	mu       sync.Mutex
	received uint64
	dropped  uint64
}

func (c *frameCounts) record(drop bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.received++
	if drop {
		c.dropped++
	}
}

func (c *frameCounts) totals() (uint64, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.received, c.dropped
}

func screenIndexes(conn *webrtc.PeerConnection) map[webrtc.SSRC]int {
	screens := map[webrtc.SSRC]int{}

	for _, receiver := range conn.GetReceivers() {
		for _, track := range receiver.Tracks() {
			if track == nil || track.Kind() != webrtc.RTPCodecTypeVideo {
				continue
			}

			if index, ok := screenIndex(track); ok {
				screens[track.SSRC()] = index
			}
		}
	}

	return screens
}

func (call *stream) reports() map[string]any {
	screens := screenIndexes(call.peer)
	result := map[string]any{}

	for _, entry := range call.peer.GetStats() {
		switch stat := entry.(type) {
		case webrtc.ICECandidatePairStats:
			if stat.Nominated && stat.State == webrtc.StatsICECandidatePairStateSucceeded {
				result[stat.ID] = map[string]any{
					"id": stat.ID, "type": stat.Type, "state": stat.State, "nominated": true,
					"currentRoundTripTime": stat.CurrentRoundTripTime,
					"bytesReceived":        stat.BytesReceived, "bytesSent": stat.BytesSent,
				}
			}
		case webrtc.InboundRTPStreamStats:
			if index, ok := screens[stat.SSRC]; ok {
				report := map[string]any{
					"id": stat.ID, "type": stat.Type, "trackIdentifier": "screen-" + strconv.Itoa(index),
					"packetsReceived": stat.PacketsReceived, "packetsLost": stat.PacketsLost, "jitter": stat.Jitter,
				}

				if counts := call.frames[index].Load(); counts != nil && counts.ssrc == stat.SSRC {
					report["framesReceived"], report["framesDropped"] = counts.totals()
				}

				result[stat.ID] = report
			}
		}
	}

	return result
}
