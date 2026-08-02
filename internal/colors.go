package internal

import "fmt"

var NamedColors = map[string]string{
	"red":     "#FF4444",
	"blue":    "#4488FF",
	"purple":  "#7F77DD",
	"white":   "#FFFFFF",
	"green":   "#44DD66",
	"yellow":  "#FFDD44",
	"orange":  "#FF8844",
	"black":   "#222222",
	"cyan":    "#44DDFF",
	"magenta": "#FF44FF",
	"pink":    "#FF88CC",
	"gray":    "#888888",
}

func ResolveColor(name string) (string, error) {
	if hex, ok := NamedColors[name]; ok {
		return hex, nil
	}
	return "", fmt.Errorf("cor '%s' desconhecida", name)
}
