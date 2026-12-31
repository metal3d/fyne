//go:build !no_emoji

package theme

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed font/NotoColorEmoji.ttf
var emojiFontData []byte

var emoji = &fyne.StaticResource{
	StaticName:    "NotoColorEmoji.ttf",
	StaticContent: emojiFontData,
}
