// views/rig.go
// System: chaoscore-site
// Geometry for the hologram's transmitter ring and emission table (Signal House, headquarters_art.gd).
package views

import (
	"fmt"
	"math"
	"strings"
)

// The rig SVG uses a 1000x1050 viewBox. The emblem is centred at (rigCX, rigCY)
// and rigEmblem wide; static/js/hologram.js places the canvas emblem the same way.
// Godot sizes (emblem width 7.78) are scaled by rigEmblem/7.78.
const (
	rigCX     = 500.0
	rigCY     = 470.0
	rigEmblem = 620.0
	rigUnit   = rigEmblem / 7.78
	rigTableY = rigCY + 4.655*rigUnit // emission table, below the emblem centre
	rigTilt   = 0.24                  // ellipse squash for the table's horizontal rings
	segments  = 48                    // _signal_house draws its rings in 48 pieces
)

// rigPoint is a 2D point in rig space.
type rigPoint struct{ X, Y float64 }

// ringPoint is on the vertical transmitter ring: segment 0 at the top, clockwise.
func ringPoint(i int, r float64) rigPoint {
	a := 2 * math.Pi * float64(i) / segments
	return rigPoint{rigCX + r*math.Sin(a), rigCY - r*math.Cos(a)}
}

// tablePoint is on a horizontal ring of the emission table, seen from slightly above.
func tablePoint(i int, r float64) rigPoint {
	a := 2 * math.Pi * float64(i) / segments
	return rigPoint{rigCX + r*math.Sin(a), rigTableY + r*math.Cos(a)*rigTilt}
}

// ringArcs is the path for the transmitter ring: nine segments lit in every twelve.
func ringArcs() string {
	r := 4.31 * rigUnit
	var b strings.Builder
	for i := 0; i < segments; i += 12 {
		p := ringPoint(i, r)
		q := ringPoint(i+9, r)
		fmt.Fprintf(&b, "M%.1f %.1fA%.1f %.1f 0 0 1 %.1f %.1f", p.X, p.Y, r, r, q.X, q.Y)
	}
	return b.String()
}

// ringTicks is the path for the gold ticks outside the ring; every sixth is long.
func ringTicks() string {
	var b strings.Builder
	for i := 0; i < segments; i += 2 {
		outer := 4.54
		if i%6 == 0 {
			outer = 4.72
		}
		p := ringPoint(i, 4.45*rigUnit)
		q := ringPoint(i, outer*rigUnit)
		fmt.Fprintf(&b, "M%.1f %.1fL%.1f %.1f", p.X, p.Y, q.X, q.Y)
	}
	return b.String()
}

// tableSpokes is the path for the gold spokes between the table's two rings.
func tableSpokes() string {
	var b strings.Builder
	for i := 0; i < segments; i += 4 {
		p := tablePoint(i, 1.18*rigUnit)
		q := tablePoint(i, 1.56*rigUnit)
		fmt.Fprintf(&b, "M%.1f %.1fL%.1f %.1f", p.X, p.Y, q.X, q.Y)
	}
	return b.String()
}

// rigNum formats a coordinate for an SVG attribute.
func rigNum(v float64) string { return fmt.Sprintf("%.1f", v) }

// Precomputed once: the rig never changes.
var (
	rigArcs   = ringArcs()
	rigTicks  = ringTicks()
	rigSpokes = tableSpokes()
)
