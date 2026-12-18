package protocol

import "fmt"

// BuildEvenHubRebuildTextLayers rebuilds an interactive text container with
// independently positioned native text layers. The brightness field (14) is
// defined by Even's enterprise SDK G2EvenHubCommands.swift / G2EvenHubCodec.kt.
func BuildEvenHubRebuildTextLayers(name, content string, magic int, geometry EvenHubGeometry, style EvenHubTextStyle, layers []EvenHubText) ([]byte, error) {
	if len(layers) > 7 {
		return nil, fmt.Errorf("invalid EvenHub text layer count: %d", len(layers))
	}
	main, err := evenHubTextObject(1, name, content, true, geometry, style)
	if err != nil {
		return nil, err
	}
	rebuild := protoUint(1, 1+len(layers))
	rebuild = append(rebuild, protoMessage(3, main)...)
	ids := map[int]bool{1: true}
	for _, layer := range layers {
		if layer.ID <= 0 || ids[layer.ID] {
			return nil, fmt.Errorf("invalid EvenHub text layer ID: %d", layer.ID)
		}
		ids[layer.ID] = true
		object, err := evenHubTextLayerObject(layer)
		if err != nil {
			return nil, err
		}
		rebuild = append(rebuild, protoMessage(3, object)...)
	}
	payload := protoUint(1, EvenHubCommandRebuildPage)
	payload = append(payload, protoUint(2, magic)...)
	return append(payload, protoMessage(7, rebuild)...), nil
}

func evenHubTextLayerObject(layer EvenHubText) ([]byte, error) {
	object, err := evenHubTextObject(layer.ID, layer.Name, layer.Content, false, layer.Geometry, EvenHubTextStyle{})
	if err != nil {
		return nil, err
	}
	if layer.TextColor != nil {
		if color := *layer.TextColor; color < 0 || color > 4 {
			return nil, fmt.Errorf("invalid EvenHub text brightness: %d", color)
		}
		object = append(object, protoUintPresent(14, *layer.TextColor)...)
	}
	return object, nil
}
