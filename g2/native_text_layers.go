package g2

import (
	"context"
	"errors"

	"github.com/Wang-Yu-Che/even-g2-go/ble"

	"github.com/Wang-Yu-Che/even-g2-go/protocol"
)

// ShowTextWithLayers renders an interactive native text page and independent
// text layers in one acknowledged rebuild, without sending any bitmap data.
func (c *Client) ShowTextWithLayers(ctx context.Context, name, content string, style TextStyle, layers []protocol.EvenHubText) error {
	c.nativeMu.Lock()
	defer c.nativeMu.Unlock()
	if c.Left.State() != Ready || c.Right.State() != Ready {
		return ble.ErrDisconnected
	}
	if !c.nativeCreated {
		if err := c.prepareNative(ctx); err != nil {
			return err
		}
		defer c.startHeartbeat(ctx)
	}
	// Existing native pages already have a live heartbeat. The EvenHub
	// write lock serializes it with this rebuild without restarting its timer.
	magic := c.nextEvenHubMagic()
	payload, err := protocol.BuildEvenHubRebuildTextLayers(name, content, magic,
		protocol.EvenHubGeometry{X: style.X, Y: style.Y, Width: style.Width, Height: style.Height},
		protocol.EvenHubTextStyle{BorderWidth: style.BorderWidth, BorderColor: style.BorderColor, BorderRadius: style.BorderRadius, PaddingLength: style.PaddingLength}, layers)
	if err != nil {
		return err
	}
	if err := c.sendNativeCommand(ctx, payload, magic); err != nil {
		return err
	}
	c.nativeShape = nativeShapeText
	c.nativeIcons = nil
	return nil
}

// RefreshNativeText updates one container of an existing native text page
// while preserving its heartbeat and waiting for the device acknowledgement.
func (c *Client) RefreshNativeText(ctx context.Context, name, content string, containerID int) error {
	c.nativeMu.Lock()
	defer c.nativeMu.Unlock()
	if c.Left.State() != Ready || c.Right.State() != Ready {
		return ble.ErrDisconnected
	}
	if !c.nativeCreated || c.nativeShape != nativeShapeText {
		return errors.New("native text page is not active")
	}
	magic := c.nextEvenHubMagic()
	payload, err := protocol.BuildEvenHubTextUpgrade(name, content, magic, containerID)
	if err != nil {
		return err
	}
	return c.sendNativeCommand(ctx, payload, magic)
}
