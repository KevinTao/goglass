package main

import (
	sty "github.com/egoist/mygo/style"

	"github.com/kevintao/goglass/theme"
)

// Palette covers the window colors. For the extra glass colors, register
// LightDark pairs once so a style follows its nearest ui.Themed scope.
var (
	galleryEdge        = sty.LightDark(theme.Light().Edge, theme.Dark().Edge)
	galleryLift        = sty.LightDark(theme.Light().Lift, theme.Dark().Lift)
	galleryState       = sty.LightDark(theme.Light().State, theme.Dark().State)
	galleryHover       = sty.LightDark(theme.Light().Hover, theme.Dark().Hover)
	galleryPanel       = sty.LightDark(theme.Light().Panel, theme.Dark().Panel)
	galleryPopover     = sty.LightDark(theme.Light().Popover, theme.Dark().Popover)
	galleryPopoverEdge = sty.LightDark(theme.Light().PopoverEdge, theme.Dark().PopoverEdge)
	galleryProgress    = sty.LightDark(theme.Light().Progress, theme.Dark().Progress)
	galleryDanger      = sty.LightDark(theme.Light().Destructive, theme.Dark().Destructive)
	galleryPrimary     = sty.LightDark(theme.Light().Primary, theme.Dark().Primary)
	photoNote          = sty.LightDark(theme.Light().MutedText.MixOklab(theme.Light().Foreground, .45), theme.Dark().MutedText.MixOklab(theme.Dark().Foreground, .45))
	fastRegion         = sty.LightDark(sty.Oklch(.55, .16, 150), sty.Oklch(.72, .16, 150))
	slowRegion         = sty.LightDark(sty.Oklch(.62, .16, 75), sty.Oklch(.78, .15, 78))
)
