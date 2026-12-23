package main

import (
	"encoding/json"
	"strconv"
	"strings"
)

func copyReply(raw string, write func(string) bool) string {
	var request struct {
		Seq  uint32
		Text string
	}
	if json.Unmarshal([]byte(raw), &request) != nil || request.Seq == 0 {
		return ""
	}

	ok := request.Text != "" && !strings.ContainsRune(request.Text, 0) && write(request.Text)

	return "window.copyReply?.(" + strconv.FormatUint(uint64(request.Seq), 10) + "," + strconv.FormatBool(ok) + ")"
}
