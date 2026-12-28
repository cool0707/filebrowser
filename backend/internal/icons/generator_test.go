package icons

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
	"github.com/kovidgoyal/imaging"
)

func TestGenerateMaskableIconKeepsCanvasOpaque(t *testing.T) {
	originalCacheDir := settings.Config.Server.CacheDir
	settings.Config.Server.CacheDir = t.TempDir()
	t.Cleanup(func() { settings.Config.Server.CacheDir = originalCacheDir })
	if err := os.MkdirAll(settings.PWAIconsCacheDir(), 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		background color.Color
		inset      int
		source     func(*image.RGBA)
	}{
		{
			name:       "transparent padding",
			background: color.White,
			inset:      9, // Nothing near the corners, so the art fills the safe zone
			source: func(img *image.RGBA) {
				img.Set(5, 5, color.RGBA{R: 20, G: 40, B: 200, A: 255})
			},
		},
		{
			name:       "opaque edge",
			background: color.NRGBA{R: 200, G: 100, B: 50, A: 255},
			inset:      16,
			source: func(img *image.RGBA) {
				for x := 0; x < 12; x++ {
					img.Set(x, 0, color.RGBA{R: 200, G: 100, B: 50, A: 255})
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 12, 12))
			tt.source(source)
			var sourceData bytes.Buffer
			if err := png.Encode(&sourceData, source); err != nil {
				t.Fatal(err)
			}

			const size = 96
			icon := iconSize{size: size, name: "maskable.png", maskable: true}
			if err := generateMaskableIcon(sourceData.Bytes(), icon); err != nil {
				t.Fatal(err)
			}
			output, err := imaging.Open(filepath.Join(settings.PWAIconsCacheDir(), icon.name))
			if err != nil {
				t.Fatal(err)
			}

			if output.Bounds().Dx() != size || output.Bounds().Dy() != size {
				t.Fatalf("got bounds %v, want %dx%d", output.Bounds(), size, size)
			}
			want, ok := color.NRGBAModel.Convert(tt.background).(color.NRGBA)
			if !ok {
				t.Fatalf("background color %#v is not NRGBA", tt.background)
			}
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					outsideArt := x < tt.inset || x >= size-tt.inset || y < tt.inset || y >= size-tt.inset
					got, ok := color.NRGBAModel.Convert(output.At(x, y)).(color.NRGBA)
					if !ok {
						t.Fatalf("pixel (%d,%d) is not NRGBA", x, y)
					}
					if got.A != 255 {
						t.Fatalf("pixel (%d,%d) has alpha %d, want opaque", x, y, got.A)
					}
					if outsideArt && got != want {
						t.Fatalf("pixel (%d,%d) got %#v, want background %#v", x, y, got, want)
					}
				}
			}
		})
	}
}

func TestMaskableBackgroundOpaqueCorner(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 12, 12))
	img.Set(0, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})

	got := maskableBackground(img)
	want := color.NRGBA{R: 10, G: 20, B: 30, A: 255}
	if got != want {
		t.Fatalf("opaque corner: got %#v, want %#v", got, want)
	}
}

func TestMaskableBackgroundOpaqueEdge(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 12, 12))
	img.Set(6, 0, color.RGBA{R: 200, G: 100, B: 50, A: 255})

	got := maskableBackground(img)
	want := color.NRGBA{R: 200, G: 100, B: 50, A: 255}
	if got != want {
		t.Fatalf("opaque edge: got %#v, want %#v", got, want)
	}
}

func TestMaskableBackgroundAllTransparent(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 12, 12))
	if got := maskableBackground(img); got != color.White {
		t.Fatalf("all transparent: got %#v, want white", got)
	}
}

func TestDefaultBackgroundColor(t *testing.T) {
	saved := settings.Config
	defer func() { settings.Config = saved }()


	settings.Config.Frontend.Styling.DarkBackground = "#111111"
	settings.Config.Frontend.Styling.LightBackground = "#ffffff"

	settings.Config.UserDefaults.UI.DarkMode = users.DarkModeDark
	if got := settings.DefaultBackgroundColor(); got != "#111111" {
		t.Fatalf("dark branch: got %q, want %q", got, "#111111")
	}

	settings.Config.UserDefaults.UI.DarkMode = users.DarkModeLight
	if got := settings.DefaultBackgroundColor(); got != "#ffffff" {
		t.Fatalf("light branch (dark disabled): got %q, want %q", got, "#ffffff")
	}

	settings.Config.UserDefaults.UI.DarkMode = ""
	if got := settings.DefaultBackgroundColor(); got != "#ffffff" {
		t.Fatalf("light branch (unset): got %q, want %q", got, "#ffffff")
	}
}

func TestMaskableDefaultIcon(t *testing.T) {
	originalCacheDir := settings.Config.Server.CacheDir
	settings.Config.Server.CacheDir = t.TempDir()
	t.Cleanup(func() { settings.Config.Server.CacheDir = originalCacheDir })
	if err := os.MkdirAll(settings.PWAIconsCacheDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("../../../frontend/public/img/icons/favicon.png")
	if err != nil {
		t.Fatal(err)
	}
	background := color.NRGBA{R: 0x14, G: 0x1d, B: 0x24, A: 255}
	// The largest one is bigger than the source
	for _, size := range []int{192, 512, 1024} {
		if err := generateMaskableIcon(source, iconSize{size: size, name: "maskable.png", maskable: true}); err != nil {
			t.Fatal(err)
		}
		output, err := imaging.Open(filepath.Join(settings.PWAIconsCacheDir(), "maskable.png"))
		if err != nil {
			t.Fatal(err)
		}
		folder := image.Rectangle{}
		for y := range size {
			for x := range size {
				got, ok := color.NRGBAModel.Convert(output.At(x, y)).(color.NRGBA)
				if !ok || got.A != 255 {
					t.Fatalf("size %d: pixel (%d,%d) is not opaque", size, x, y)
				}
				if got.R > 200 && got.G > 200 && got.B > 200 {
					t.Fatalf("size %d: pixel (%d,%d) is white", size, x, y)
				}
				if got.B > 200 {
					folder = folder.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if got := color.NRGBAModel.Convert(output.At(0, 0)); got != background {
			t.Errorf("size %d: got background %v, want %v", size, got, background)
		}
		if ratio := float64(folder.Dx()) / float64(size); ratio < 0.5 || ratio > 0.6 {
			t.Errorf("size %d: the folder fills %.2f of the width", size, ratio)
		}
	}
}
