package viewer

import (
	"encoding/json"
	"strconv"

	"github.com/pion/webrtc/v4"
)

func (call *stream) stats(request uint64) {
	raw, err := json.Marshal(reports(call.peer))
	if err != nil {
		raw = []byte("{}")
	}

	call.emit(event{Kind: "stats", Request: request, Value: string(raw)})
}

func screenNames(conn *webrtc.PeerConnection) map[webrtc.SSRC]string {
	screens := map[webrtc.SSRC]string{}

	for _, receiver := range conn.GetReceivers() {
		for _, track := range receiver.Tracks() {
			if track == nil || track.Kind() != webrtc.RTPCodecTypeVideo {
				continue
			}

			if index, ok := screenIndex(track); ok {
				screens[track.SSRC()] = "screen-" + strconv.Itoa(index)
			}
		}
	}

	return screens
}

func reports(conn *webrtc.PeerConnection) map[string]any {
	screens := screenNames(conn)
	result := map[string]any{}

	for _, entry := range conn.GetStats() {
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
			if name, ok := screens[stat.SSRC]; ok {
				result[stat.ID] = map[string]any{
					"id": stat.ID, "type": stat.Type, "trackIdentifier": name,
					"packetsReceived": stat.PacketsReceived, "packetsLost": stat.PacketsLost, "jitter": stat.Jitter,
				}
			}
		}
	}

	return result
}
