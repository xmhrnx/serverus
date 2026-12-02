// Package scenes plays short wizarding scenes while the app waits on
// something slow: connecting to a new server, shutting one down,
// restarting it, transferring or deleting files. They're original
// animations of the app's own characters, shown in a corner without
// getting in the way, and Muggle mode turns them off.
package scenes

import (
	"bytes"
	"image"
	_ "image/png" // the sprites
	"io/fs"
	"sync"
)

// sprites are the characters, drawn by scripts/make_scenes.py.
type sprites struct {
	walk   [2]image.Image
	cast   image.Image
	wizard image.Image
	doe    image.Image
}

var (
	loadOnce sync.Once
	art      sprites
)

// Load reads the sprites from the app's embedded files.
func Load(files fs.FS) error {
	var err error
	loadOnce.Do(func() {
		read := func(name string) image.Image {
			if err != nil {
				return nil
			}
			var data []byte
			data, err = fs.ReadFile(files, "scenes/"+name+".png")
			if err != nil {
				return nil
			}
			var img image.Image
			img, _, err = image.Decode(bytes.NewReader(data))
			return img
		}
		art = sprites{
			walk:   [2]image.Image{read("serverus-walk-1"), read("serverus-walk-2")},
			cast:   read("serverus-cast"),
			wizard: read("wizard"),
			doe:    read("doe"),
		}
	})
	return err
}
