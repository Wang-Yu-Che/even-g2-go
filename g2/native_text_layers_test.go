package g2

import (
	"testing"

	"github.com/Wang-Yu-Che/even-g2-go/ble"
	"github.com/Wang-Yu-Che/even-g2-go/protocol"
)

func TestNativeTextRefreshPreservesRunningHeartbeat(t *testing.T) {
	transport := &recordingTransport{}
	client := testClient(transport)
	client.setState(Ready)
	client.nativeCreated = true
	client.nativeShape = nativeShapeText
	client.evenHubActive = true
	stopped := false
	client.heartbeatCancel = func() { stopped = true }
	transport.writeHook = func(arm ble.Arm, frame []byte) {
		if arm != ble.Right || len(frame) < 14 || frame[6] != protocol.EvenHubServiceID {
			return
		}
		payload := frame[8 : len(frame)-2]
		if len(payload) < 4 || payload[0] != 0x08 || payload[2] != 0x10 {
			return
		}
		switch payload[1] {
		case protocol.EvenHubCommandRebuildPage, protocol.EvenHubCommandUpdateText:
			ack := []byte{0x08, payload[1] + 1, 0x10, payload[3], 0x1A, 0x02, 0x08, 0x06}
			client.HandleNotification(ble.Right, protocol.BuildPacket(1, protocol.EvenHubServiceID, 0, ack))
		}
	}
	if err := client.ShowTextWithLayers(t.Context(), "terminal-live", "~ > l", TextStyle{Width: 576, Height: 288}, nil); err != nil {
		t.Fatal(err)
	}
	if err := client.RefreshNativeText(t.Context(), "terminal-live", "~ > ls", 1); err != nil {
		t.Fatal(err)
	}
	if stopped {
		t.Fatal("native text refresh stopped the running heartbeat")
	}
	if len(transport.writes) != 2 {
		t.Fatalf("expected two acknowledged text writes, got %d", len(transport.writes))
	}
}
