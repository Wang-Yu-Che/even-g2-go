package g2

import (
	"context"
	"testing"
	"time"

	"github.com/Wang-Yu-Che/even-g2-go/ble"
)

type pairThenWaitTransport struct {
	cancelled bool
}

func (t *pairThenWaitTransport) Scan(ctx context.Context, report func(ble.ScanResult)) error {
	report(ble.ScanResult{Arm: ble.Left, Name: "Even G2_L_ABCD", Address: "left"})
	report(ble.ScanResult{Arm: ble.Right, Name: "Even G2_R_ABCD", Address: "right"})
	<-ctx.Done()
	t.cancelled = true
	return ctx.Err()
}

func (t *pairThenWaitTransport) Connect(context.Context, ble.Arm, ble.ScanResult) error { return nil }
func (t *pairThenWaitTransport) Write(context.Context, ble.Arm, []byte) error           { return nil }
func (t *pairThenWaitTransport) Subscribe(context.Context, ble.Arm) (<-chan []byte, error) {
	return nil, nil
}
func (t *pairThenWaitTransport) Close() error { return nil }

func TestScanDevicesPairsMatchingArms(t *testing.T) {
	transport := &recordingTransport{scanResults: []ble.ScanResult{
		{Arm: ble.Right, Name: "Even G2_R_ABCD", Address: "right"},
		{Arm: ble.Left, Name: "Even G2_L_ABCD", Address: "left"},
	}}
	devices, err := scanDevices(t.Context(), transport, ScanOptions{Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].Left.Address != "left" || devices[0].Right.Address != "right" {
		t.Fatalf("devices = %#v", devices)
	}
}

func TestScanDevicesStopsAsSoonAsPairIsFound(t *testing.T) {
	transport := &pairThenWaitTransport{}
	devices, err := scanDevices(t.Context(), transport, ScanOptions{Timeout: time.Hour, StopAfterPair: true})
	if err != nil {
		t.Fatal(err)
	}
	if !transport.cancelled || len(devices) != 1 {
		t.Fatalf("cancelled = %v, devices = %#v", transport.cancelled, devices)
	}
}

func TestScanDevicesRejectsAmbiguousMultipleArms(t *testing.T) {
	transport := &recordingTransport{scanResults: []ble.ScanResult{
		{Arm: ble.Left, Name: "Even G2_L_A", Address: "left-a"},
		{Arm: ble.Left, Name: "Even G2_L_B", Address: "left-b"},
		{Arm: ble.Right, Name: "Even G2_R_B", Address: "right-b"},
	}}
	_, err := scanDevices(t.Context(), transport, ScanOptions{Timeout: time.Second})
	if err != ErrMultipleDevices {
		t.Fatalf("error = %v, want ErrMultipleDevices", err)
	}
}
