package route

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRouteKeepsOnlyCurrentIcons(t *testing.T) {
	icon := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><circle cx="12" cy="12" r="9"/></svg>`)
	nodes := []Node{{ID: "a", Icon: icon}, {ID: "b", Icon: icon}}
	var st *routeState
	tt := ui.NewTester(func(c *ui.Context) {
		r := New(c, nodes, Animated(false))
		st = ui.Local(r.Element, "gg:route-state", func() routeState { return routeState{} })
	}, 440, 100)
	cached := st.icons[string(icon)]
	if len(st.icons) != 1 || cached == nil || cached.svg == nil {
		t.Fatal("expected one parsed SVG shared by both nodes")
	}
	tt.Frame()
	if got := st.icons[string(icon)]; got == nil || got.svg != cached.svg {
		t.Fatal("unchanged SVG was parsed again")
	}

	for i := range 40 {
		nodes[0].Icon = fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><circle cx="12" cy="12" r="%d"/></svg>`, i+1)
		nodes[1].Icon = fmt.Appendf(nil, "invalid SVG %d", i)
		tt.Frame()
		valid, invalid := st.icons[string(nodes[0].Icon)], st.icons[string(nodes[1].Icon)]
		if len(st.icons) != 2 || valid == nil || valid.svg == nil || invalid == nil || invalid.svg != nil {
			t.Fatalf("frame %d retained old icons or cached the current icons incorrectly", i)
		}
	}
	nodes = nil
	tt.Frame()
	if st.icons != nil {
		t.Fatal("an empty route retained its SVG cache")
	}
}
