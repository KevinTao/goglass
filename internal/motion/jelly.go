package motion

import (
	"github.com/egoist/mygo/ui"

	pub "github.com/kevintao/goglass/motion"
)

const (
	StripScale = pub.StripScale
	BloomDelay = pub.BloomDelay
	PressHold  = pub.PressHold

	FlexOmega = pub.FlexOmega
	FlexZeta  = pub.FlexZeta
)

var (
	Track          = pub.Track
	SlideSize      = pub.SlideSize
	Bloom          = pub.Bloom
	BloomBack      = pub.BloomBack
	BarLift        = pub.BarLift
	BarLiftBack    = pub.BarLiftBack
	Follow         = pub.Follow
	FollowBack     = pub.FollowBack
	Jelly          = pub.Jelly
	SurfaceTension = pub.SurfaceTension

	PaneDeform       = pub.PaneDeform
	KnobDeform       = pub.KnobDeform
	SwitchDeform     = pub.SwitchDeform
	PaginationDeform = pub.PaginationDeform
)

type (
	FlexSpring = pub.FlexSpring
	DeformSpec = pub.DeformSpec
)

func SlideSpring(distance float32) ui.Animation               { return pub.SlideSpring(distance) }
func Soft(v, limit float32) float32                           { return pub.Soft(v, limit) }
func PressBloom(active func() bool) *ui.Animated              { return pub.PressBloom(active) }
func BarScale(active func() bool, s float32) *ui.Animated     { return pub.BarScale(active, s) }
func VelocityDeform(v float32, spec DeformSpec) (s, l float32) { return pub.VelocityDeform(v, spec) }
func StretchSize(w, h, stretch float32) (sw, sh float32)      { return pub.StretchSize(w, h, stretch) }
func ScalePrecision(radiusPx float64) float64                 { return pub.ScalePrecision(radiusPx) }
func TrayReturn(base ui.Animation, radiusPx float64) ui.Animation {
	return pub.TrayReturn(base, radiusPx)
}
