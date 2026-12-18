package protocol

import (
	"bytes"
	"testing"
)

func TestBuildEvenHubRebuildTextLayersBrightness(t *testing.T) {
	color := 2
	layer := EvenHubText{
		ID: 2, Name: "hint", Content: "s", TextColor: &color,
		Geometry: EvenHubGeometry{X: 40, Y: 32, Width: 100, Height: 27},
	}
	payload, err := BuildEvenHubRebuildTextLayers("terminal-live", "~ > l", 9, EvenHubFullLens, EvenHubTextStyle{}, []EvenHubText{layer})
	if err != nil {
		t.Fatal(err)
	}
	// Field 14 is the native text brightness; only layer 2 carries it.
	if !bytes.Contains(payload, []byte{0x62, 0x01, 's', 0x70, 0x02}) {
		t.Fatalf("missing suggestion and brightness: % X", payload)
	}
	color = 0
	payload, err = BuildEvenHubRebuildTextLayers("terminal-live", "~ > l", 9, EvenHubFullLens, EvenHubTextStyle{}, []EvenHubText{layer})
	if err != nil || !bytes.Contains(payload, []byte{0x62, 0x01, 's', 0x70, 0x00}) {
		t.Fatalf("explicit zero brightness not encoded: % X, %v", payload, err)
	}
	color = 5
	if _, err := BuildEvenHubRebuildTextLayers("terminal-live", "~ > l", 9, EvenHubFullLens, EvenHubTextStyle{}, []EvenHubText{layer}); err == nil {
		t.Fatal("expected invalid text brightness to fail")
	}
}
