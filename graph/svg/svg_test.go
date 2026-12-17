package svg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"testing"
)

type svgRect struct {
	X      int    `xml:"x,attr"`
	Y      int    `xml:"y,attr"`
	Width  int    `xml:"width,attr"`
	Height int    `xml:"height,attr"`
	Style  string `xml:"style,attr"`
}

type svgDocument struct {
	XMLName xml.Name  `xml:"svg"`
	Width   int       `xml:"width,attr"`
	Height  int       `xml:"height,attr"`
	Rects   []svgRect `xml:"rect"`
}

func parseSVG(t *testing.T, buffer bytes.Buffer) svgDocument {
	t.Helper()
	var document svgDocument
	if err := xml.Unmarshal(buffer.Bytes(), &document); err != nil {
		t.Fatalf("invalid SVG: %v\n%s", err, buffer.String())
	}
	if document.XMLName.Space != "http://www.w3.org/2000/svg" {
		t.Errorf("unexpected SVG namespace: %q", document.XMLName.Space)
	}
	return document
}

func TestWeekSVGOutput(t *testing.T) {
	tests := []struct {
		name        string
		frequencies []int
		highlight   bool
		styles      []string
	}{
		{name: "empty"},
		{name: "zero", frequencies: []int{0}, styles: []string{"fill:#000000; value:0"}},
		{name: "highlight zero", frequencies: []int{0, 0}, highlight: true, styles: []string{"fill:#000000; value:0", "fill:#FF0000; value:0"}},
		{name: "highlight preserves activity", frequencies: []int{0, 1, 2, 3}, highlight: true, styles: []string{"fill:#000000; value:0", "fill:#006D32; value:1", "fill:#26A641; value:2", "fill:#39D353; value:3"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			document := parseSVG(t, GetWeekSVG(test.frequencies, test.highlight))
			width := len(test.frequencies)*20 + 10
			if document.Width != width || document.Height != 20 {
				t.Fatalf("canvas = %dx%d, want %dx20", document.Width, document.Height, width)
			}
			if len(document.Rects) != len(test.frequencies)+1 {
				t.Fatalf("rectangles = %d, want %d", len(document.Rects), len(test.frequencies)+1)
			}
			if background := document.Rects[0]; background != (svgRect{Width: width, Height: 20, Style: "fill:black"}) {
				t.Errorf("unexpected background: %+v", background)
			}
			for index, style := range test.styles {
				want := svgRect{X: index*20 + 10, Y: 5, Width: 10, Height: 10, Style: style}
				if got := document.Rects[index+1]; got != want {
					t.Errorf("day %d = %+v, want %+v", index, got, want)
				}
			}
		})
	}
}

func TestYearSVGLayout(t *testing.T) {
	for _, days := range []int{0, 1, 7, 8, 365, 366} {
		t.Run(fmt.Sprint(days), func(t *testing.T) {
			frequencies := make([]int, days)
			for index := range frequencies {
				frequencies[index] = 1
			}
			document := parseSVG(t, GetYearSVG(frequencies, false))
			if len(document.Rects) != days {
				t.Fatalf("day rectangles = %d, want %d", len(document.Rects), days)
			}
			seen := make(map[[2]int]bool)
			for index, rect := range document.Rects {
				position := [2]int{rect.X, rect.Y}
				if seen[position] {
					t.Errorf("day %d overlaps an earlier day", index)
				}
				seen[position] = true
				if rect.Width != 10 || rect.Height != 10 || rect.X < 0 || rect.Y < 0 || rect.X+rect.Width > document.Width || rect.Y+rect.Height > document.Height {
					t.Errorf("day %d outside canvas %dx%d: %+v", index, document.Width, document.Height, rect)
				}
				if rect.Style != "fill:#006D32; value:1" {
					t.Errorf("day %d style = %q", index, rect.Style)
				}
				if index > 0 {
					previous := document.Rects[index-1]
					if index%7 == 0 {
						if rect.X <= previous.X || rect.Y != document.Rects[0].Y {
							t.Errorf("day %d did not start next week", index)
						}
					} else if rect.X != previous.X || rect.Y <= previous.Y {
						t.Errorf("day %d did not advance within week", index)
					}
				}
			}
		})
	}
}
