// Command surface compares the same controls inside glass and flat cards.
//
//	go run ./examples/surface
//	go run ./examples/surface -shot surface.png
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/internal/face"
	"github.com/kevintao/goglass/theme"
)

const width, height = 800, 460

func main() {
	shot := flag.String("shot", "", "write a headless PNG preview")
	flag.Parse()
	if *shot != "" {
		tt := ui.NewTester(view, width, height)
		defer tt.Close()
		tt.SetScale(2)
		tt.Advance(time.Second)
		f, err := os.Create(*shot)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "GoGlass · Surface", Width: width, Height: height,
			MinWidth: width, MinHeight: height, Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func view() {
	policy, family := ui.NewSignal(0), ui.NewSignal(2)
	mode := func() theme.SurfaceMode { return theme.SurfaceMode(policy.Get()) }
	skin := func() theme.Skin {
		return [...]theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens}[family.Get()]
	}
	ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.Center)).
		Draw(backdrop).Children(func() {
		ui.Column().Style(sty.Width(696), sty.Gap(26)).Children(func() {
			ui.Column().Style(sty.Gap(6)).Children(func() {
				ui.Text("Surface  ·  表面继承").Style(sty.FontSize(26), sty.FontWeight(650))
				ui.Text("切换按钮策略，观察同一组按钮在两种卡片上的变化。").Style(sty.FontSize(14))
			})
			ui.Row().Style(sty.Gap(24)).Children(func() {
				picker("按钮策略", policy, "Auto", "Flat", "Glass")
				picker("材质皮肤", family, "Solid", "Liquid", "Lens")
			})
			ui.Row().Style(sty.Gap(24)).Children(func() {
				panel("Glass", theme.SurfaceGlass, skin, mode)
				panel("Flat", theme.SurfaceFlat, skin, mode)
			})
		})
	})
}

func picker(name string, selected *ui.Signal[int], labels ...string) {
	ui.Column().Style(sty.Width(336), sty.Gap(8)).Children(func() {
		ui.Text(name).Style(sty.FontWeight(550))
		segmented.New(selected, segmented.Labels(labels...), segmented.Name(name), segmented.Equal(true),
			segmented.OnSelect(func(i int) { selected.Set(i) })).Style(sty.Width(sty.Fill))
	})
}

func panel(name string, parent theme.SurfaceMode, skin func() theme.Skin, mode func() theme.SurfaceMode) {
	count := ui.NewSignal(0)
	card.New(card.Skin(skin), card.Surface(parent), card.Content(func() {
		c := ui.Current()
		flat := face.FlatSurface(c, mode, face.GlassAncestor(c), false)
		ui.Column().Style(sty.Gap(18), sty.Padding(6)).Children(func() {
			ui.Column().Style(sty.Gap(5)).Children(func() {
				ui.Text(name+" 卡片").Style(sty.FontSize(20), sty.FontWeight(600))
				ui.Text(func() string {
					if flat() {
						return "按钮使用 Flat"
					}
					return "按钮使用 Glass"
				}).Style(sty.FontSize(14))
			})
			ui.Row().Style(sty.Gap(12)).Children(func() {
				button.New("增加一次", button.Secondary, button.Skin(skin), button.Surface(mode),
					button.Name(name+" 增加一次"), button.OnClick(func() { count.Set(count.Peek() + 1) })).Style(sty.Grow(1))
				button.New("重置", button.Outline, button.Skin(skin), button.Surface(mode),
					button.Name(name+" 重置"), button.OnClick(func() { count.Set(0) })).Style(sty.Width(90))
			})
			ui.Text(func() string { return fmt.Sprintf("点击次数   %d", count.Get()) }).Style(sty.FontSize(13))
		})
	})).Style(sty.Width(336))
}

// Fine lines crossing both panels make backdrop sampling easier to see.
func backdrop(p *ui.Painter, r ui.Rect) {
	from, to, ink := sty.Hex("#f3f5ff"), sty.Hex("#a9dfe4"), sty.Hex("#5862df")
	if p.Theme().Dark {
		from, to, ink = sty.Hex("#12172b"), sty.Hex("#0a424e"), sty.Hex("#939aff")
	}
	p.FillGradient(r, ui.LinearGradient{Angle: 140, From: from, To: to}, 0)
	for i := 0; i < 42; i++ {
		y := r.H/2 + 18 + float32(i)*5
		var curve ui.Path
		curve.MoveTo(0, y).CubeTo(.30*r.W, y+185, .64*r.W, y-165, r.W, y+10)
		p.StrokePathGradient(&curve, 2, ui.LinearGradient{Angle: 90, From: ink.Alpha(.36), To: ink.Alpha(.14)})
	}
}
