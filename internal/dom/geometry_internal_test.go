package dom

import (
	"reflect"
	"testing"
)

func TestATransformListIsReadIntoItsSteps(t *testing.T) {
	for _, c := range []struct {
		name, text string
		want       transformList
	}{
		{"none", "none", transformList{Steps: []transformStep{}, Flat: true}},
		{"none in capitals, a comment after it", " NONE/**/", transformList{Steps: []transformStep{}, Flat: true}},
		{
			"three functions",
			"scale(2) translateX(5px) translateY(5px)",
			transformList{
				Steps: []transformStep{
					{Name: "scale", Args: []float64{2}},
					{Name: "translatex", Args: []float64{5}},
					{Name: "translatey", Args: []float64{5}},
				},
				Flat: true,
			},
		},
		{
			"functions without a space between them",
			"scale(2,2)translateX(5px)",
			transformList{
				Steps: []transformStep{
					{Name: "scale", Args: []float64{2, 2}},
					{Name: "translatex", Args: []float64{5}},
				},
				Flat: true,
			},
		},
		{
			"a calc() worked out",
			"translateX(calc(2 * 2.5px))",
			transformList{Steps: []transformStep{{Name: "translatex", Args: []float64{5}}}, Flat: true},
		},
		{
			"angles in degrees",
			"rotate(0.5turn) skew(100grad, 0)",
			transformList{
				Steps: []transformStep{
					{Name: "rotate", Args: []float64{180}},
					{Name: "skew", Args: []float64{90, 0}},
				},
				Flat: true,
			},
		},
		{
			"a scale in percent",
			"scale(50%)",
			transformList{Steps: []transformStep{{Name: "scale", Args: []float64{0.5}}}, Flat: true},
		},
		{
			"a 3D function",
			"translateZ(0) rotate3d(0, 0, 1, 90deg)",
			transformList{
				Steps: []transformStep{
					{Name: "translatez", Args: []float64{0}},
					{Name: "rotate3d", Args: []float64{0, 0, 1, 90}},
				},
				Flat: false,
			},
		},
		{
			"no perspective",
			"perspective(none)",
			transformList{Steps: []transformStep{{Name: "perspective", Args: []float64{}}}, Flat: false},
		},
	} {
		got, err := readTransformList(c.text)
		if err != nil {
			t.Errorf("%s: %q is refused: %v", c.name, c.text, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q is %+v, want %+v", c.name, c.text, got, c.want)
		}
	}
}

func TestATransformListAMatrixCannotTakeIsRefused(t *testing.T) {
	for _, text := range []string{
		"",
		" ",
		"/**/",
		"\x00",
		";",
		"none;",
		"null",
		"inherit",
		"translateX    (5px)",
		"scale(2 2)",
		"scale(2, 2), translateX(5px)",
		"translateX(5em)",
		"translateX(5vw)",
		"translateX(5%)",
		"translateX(5)",
		"rotate(5)",
		"rotate(5deg, 5px, 5px)",
		"scale(sign(1em))",
		"scale(sibling-index())",
		"matrix(1, 0, 0, 1, 0)",
		"unknown(1)",
	} {
		if got, err := readTransformList(text); err == nil {
			t.Errorf("%q is read as %+v, want it refused", text, got)
		}
	}
}
