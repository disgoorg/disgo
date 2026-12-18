// Package assets holds the audio files shared by the voice examples.
package assets

import _ "embed"

var (
	// NicoDCA is an Opus stream in the [DCA0] file format.
	//
	// [DCA0]: https://github.com/bwmarrin/dca/wiki/DCA0-specification
	//go:embed nico.dca
	NicoDCA []byte

	// TestMP3 is 48kHz stereo mp3 data.
	//go:embed test.mp3
	TestMP3 []byte
)
