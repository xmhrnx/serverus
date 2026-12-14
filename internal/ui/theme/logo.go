package theme

import (
	"bytes"
	"image"
	_ "image/png" // the app icon is a PNG
)

var logo image.Image

// LoadLogo decodes the app icon for use inside the interface.
func LoadLogo(png []byte) error {
	img, _, err := image.Decode(bytes.NewReader(png))
	logo = img
	return err
}
