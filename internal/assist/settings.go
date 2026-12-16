package assist

import (
	"errors"
	"fmt"
	"math"
)

// Colour modes of the picture.
const (
	Colors24   = "24"   // full colour
	Colors16   = "16"   // 65 thousand colours (5-6-5 bits)
	Colors256  = "256"  // 256 colours (3-3-2 bits)
	ColorsGray = "gray" // shades of grey
)

// The ways the picture is carried. Tiles are JPEG pictures of the squares of the screen that changed; VP9 is a video stream.
const (
	CodecTiles = "tiles"
	CodecVP9   = "vp9"
)

// The wallpaper and the visual effects of the computer while it is looked at: as they are, or off (Windows).
const (
	EffectsOn  = "on"
	EffectsOff = "off"
)

// Settings are the parameters of the picture; the panel keeps them per account: one set for every computer and every client.
type Settings struct {
	Colors  string  `json:"colors"`
	FPS     int     `json:"fps"`     // the upper limit of the frame rate
	Mbit    float64 `json:"mbit"`    // the limit of the traffic, megabits per second
	NoLimit bool    `json:"nolimit"` // no limit of the traffic (a local network)
	Auto    bool    `json:"auto"`    // lower the quality by itself to keep to the limit
	// ShowCursor draws the pointer of the computer into the picture. It is off by default: the browser then shows its
	// own pointer, which moves without delay.
	ShowCursor bool `json:"show_cursor,omitempty"`
	// Codec is the way the picture is carried, empty for tiles. The panel sends VP9 to the helper only when the viewer of
	// that connection can decode it; a helper built without the encoder sends tiles whatever is asked.
	Codec string `json:"codec,omitempty"`
	// Ack says that the viewer of this connection confirms the pictures it has shown, so the helper may hold back new
	// ones while the network is behind. The panel sets it for each connection; it is never stored.
	Ack bool `json:"ack,omitempty"`
	// Effects "off" switches the wallpaper and the visual effects of a Windows computer off while the Assistant looks. Empty
	// comes from an application that does not know of it.
	Effects string `json:"effects,omitempty"`
}

// Limits of the settings.
const (
	MinFPS, MaxFPS   = 1, 30
	MinMbit, MaxMbit = 0.5, 20.0
	// MaxOperators is the most operators that may have the same session of a Windows computer open at once. The number
	// is one setting of the whole system (Settings, Connection), not a setting of a computer.
	MaxOperators = 4
)

// ValidOperators says whether n is a number of operators per session that the system takes.
func ValidOperators(n int) bool { return n >= 1 && n <= MaxOperators }

// DefaultSettings is the "Normal" preset of the panel.
func DefaultSettings() Settings {
	return Settings{Colors: Colors24, FPS: 15, Mbit: 4, Auto: true, Codec: CodecTiles, Effects: EffectsOn}
}

// Validate refuses what the panel and the helper would not honour.
func (s Settings) Validate() error {
	switch s.Colors {
	case Colors24, Colors16, Colors256, ColorsGray:
	default:
		return fmt.Errorf("unknown colour mode %q", s.Colors)
	}
	switch s.Codec {
	case "", CodecTiles, CodecVP9:
	default:
		return fmt.Errorf("unknown codec %q", s.Codec)
	}
	switch s.Effects {
	case "", EffectsOn, EffectsOff:
	default:
		return fmt.Errorf("unknown value of the effects %q", s.Effects)
	}
	if s.FPS < MinFPS || s.FPS > MaxFPS {
		return fmt.Errorf("frame rate must be %d..%d", MinFPS, MaxFPS)
	}
	if math.IsNaN(s.Mbit) || s.Mbit < MinMbit || s.Mbit > MaxMbit {
		return errors.New("traffic limit must be 0.5..20 Mbit/s")
	}
	return nil
}
