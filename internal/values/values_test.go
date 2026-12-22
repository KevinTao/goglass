package values

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestIntFloat32ListSkin(t *testing.T) {
	if got := Int(42)(); got != 42 {
		t.Fatalf("Int(42) = %d, want 42", got)
	}
	intSig := ui.NewSignal(3)
	getInt := Int(intSig)
	if got := getInt(); got != 3 {
		t.Fatalf("Int(signal) = %d, want 3", got)
	}
	intSig.Set(7)
	if got := getInt(); got != 7 {
		t.Fatalf("Int(signal) after Set = %d, want 7", got)
	}

	if got := Float32(120)(); got != 120 {
		t.Fatalf("Float32(120) = %v, want 120", got)
	}
	f32Sig := ui.NewSignal(float32(36.5))
	getF32 := Float32(f32Sig)
	if got := getF32(); got != 36.5 {
		t.Fatalf("Float32(signal) = %v, want 36.5", got)
	}
	f32Sig.Set(48)
	if got := getF32(); got != 48 {
		t.Fatalf("Float32(signal) after Set = %v, want 48", got)
	}

	listSig := ui.NewSignalFunc([]string{"a", "b"}, func(a, b []string) bool { return false })
	getList := List[string](listSig)
	if got := len(getList()); got != 2 {
		t.Fatalf("List(signal) len = %d, want 2", got)
	}
	listSig.Set([]string{"a", "b", "c"})
	if got := len(getList()); got != 3 {
		t.Fatalf("List(signal) after Set len = %d, want 3", got)
	}

	skinSig := ui.NewSignal(theme.SkinSolid)
	getSkin := Skin(skinSig)
	if got := getSkin(); got != theme.SkinSolid {
		t.Fatalf("Skin(signal) = %v, want SkinSolid", got)
	}
	skinSig.Set(theme.SkinLens)
	if got := getSkin(); got != theme.SkinLens {
		t.Fatalf("Skin(signal) after Set = %v, want SkinLens", got)
	}

	boolSig := ui.NewSignal(false)
	getBoolSkin := BoolSkin(boolSig, theme.SkinLiquid, theme.SkinSolid)
	if got := getBoolSkin(); got != theme.SkinSolid {
		t.Fatalf("BoolSkin(false) = %v, want SkinSolid", got)
	}
	boolSig.Set(true)
	if got := getBoolSkin(); got != theme.SkinLiquid {
		t.Fatalf("BoolSkin(true) = %v, want SkinLiquid", got)
	}
}
