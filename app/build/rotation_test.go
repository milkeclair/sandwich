package main

import (
	"encoding/xml"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestRotation(t *testing.T) {
	raw, err := os.ReadFile("../android/AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}

	var config struct {
		Activity struct {
			Changes string `xml:"http://schemas.android.com/apk/res/android configChanges,attr"`
		} `xml:"application>activity"`
	}
	if err := xml.Unmarshal(raw, &config); err != nil {
		t.Fatal(err)
	}

	values := strings.Split(config.Activity.Changes, "|")
	for _, change := range []string{"orientation", "screenSize", "screenLayout", "smallestScreenSize", "keyboardHidden", "keyboard", "density"} {
		if !slices.Contains(values, change) {
			t.Fatalf("回転時に画面が再作成され得る設定: %s", change)
		}
	}
}
