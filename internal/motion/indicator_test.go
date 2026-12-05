package motion_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/segmented"
)

func TestLoadingControlsReduceMotion(t *testing.T) {
	for _, tc := range []struct {
		name string
		role ui.Role
		view func(*ui.Context)
	}{
		{"Saving", ui.RoleButton, func(c *ui.Context) { button.New(c, "Saving", button.Loading(true)) }},
		{"Pending", ui.RoleRadio, func(c *ui.Context) {
			segmented.New(c, 0, segmented.Labels("Current", "Pending"), segmented.Pending(1))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(tc.view, 320, 100)
			tt.Advance(400 * time.Millisecond)
			animated := bytes.Clone(tt.Image().Pix)
			tt.Advance(200 * time.Millisecond)
			if bytes.Equal(animated, tt.Image().Pix) {
				t.Fatal("expected a moving loading indicator with standard preferences")
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Advance(400 * time.Millisecond)
			static := bytes.Clone(tt.Image().Pix)
			tt.Advance(200 * time.Millisecond)
			if !bytes.Equal(static, tt.Image().Pix) {
				t.Fatal("expected the busy indicator to stay still with ReduceMotion")
			}
			if item, ok := tt.AccessByRole(tc.role, tc.name); !ok || !item.Busy {
				t.Fatalf("expected a named busy control, got %+v", item)
			}
		})
	}
}
