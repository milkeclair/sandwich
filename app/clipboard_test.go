package main

import "testing"

func TestCopyLog(t *testing.T) {
	var copied string

	reply := copyReply(`{"seq":2,"text":"情報 a\nエラー b"}`, func(text string) bool {
		copied = text

		return true
	})
	if copied != "情報 a\nエラー b" || reply != "window.copyReply?.(2,true)" {
		t.Fatalf("copy = %q, reply = %q", copied, reply)
	}
}

func TestCopyFailure(t *testing.T) {
	reply := copyReply(`{"seq":3,"text":"ABCD-EFGH-JKMN"}`, func(string) bool { return false })
	if reply != "window.copyReply?.(3,false)" {
		t.Fatal(reply)
	}
}

func TestCopyInvalid(t *testing.T) {
	if reply := copyReply(`{"seq":"invalid","text":"text"}`, nil); reply != "" {
		t.Fatal(reply)
	}
}
