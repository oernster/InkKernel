// Package tools is the arithmetic of the Laboratory: each tool gives its answer or says which setting it cannot
// work with and why (REQUIREMENTS.md FR-081 to FR-084).
package tools

import "math"

const hundred, thousand = 100, 1000

// Refusal is a setting that a tool cannot work with and the reason; empty where there is an answer.
type Refusal struct{ Setting, Why string }

// Is says that the tool gives no answer.
func (r Refusal) Is() bool { return r != Refusal{} }

// The settings as the pages call them.
const (
	InShell     = "In the shell"
	Kernels     = "Kernels"
	Shell       = "Shell"
	Wanted      = "Kernels wanted"
	Share       = "Share"
	ToHand      = "Hinge to hand"
	ToNut       = "Hinge to nut"
	Squeeze     = "Squeeze the nut by"
	Force       = "Force"
	Plate       = "Plate"
	Point       = "Point"
	Start       = "Start"
	WaterBefore = "Water before"
	WaterAfter  = "Water after"
	Written     = "Written for"
	YouWant     = "You want"
	Fahrenheit  = "Fahrenheit"
	Celsius     = "Celsius"
	Ounces      = "Ounces"
	Grams       = "Grams"
	FromHectare = "From a hectare"
	Land        = "Land"
)

// Parted is where the weight of some nuts in the shell went: the share of kernels in a hundred and what was not
// weighed, in grams.
type Parted struct{ Share, Rest float64 }

// Edible parts the weight of nuts in the shell, in grams. shell is what was weighed of it; 0 for nothing.
func Edible(inShell, kernels, shell float64) (Parted, Refusal) {
	switch {
	case inShell <= 0:
		return Parted{}, Refusal{InShell, "With no nuts on the scale there is nothing to take a share of."}
	case kernels < 0:
		return Parted{}, Refusal{Kernels, "Nothing weighs less than nothing."}
	case kernels > inShell:
		return Parted{}, Refusal{Kernels, "The kernels cannot weigh more than the nuts they came from."}
	case shell < 0:
		return Parted{}, Refusal{Shell, "Nothing weighs less than nothing."}
	case kernels+shell > inShell:
		return Parted{}, Refusal{Shell, "Kernels and shell cannot weigh more together than the nuts they came from."}
	}
	return Parted{Share: hundred * kernels / inShell, Rest: inShell - kernels - shell}, Refusal{}
}

// ToCrack is how many grams in the shell hold some kernels at a share in a hundred, rounded up to a whole gram.
func ToCrack(kernels, share float64) (float64, Refusal) {
	switch {
	case kernels < 0:
		return 0, Refusal{Wanted, "Nothing weighs less than nothing."}
	case share <= 0:
		return 0, Refusal{Share, "With no kernel in the nut, no weight of nuts is enough."}
	case share > hundred:
		return 0, Refusal{Share, "A nut cannot hold more kernel than it weighs."}
	}
	const hair = 1e-9 // what the division of whole numbers may leave over
	return math.Ceil(kernels*hundred/share - hair), Refusal{}
}

// Levered is what a nutcracker does: how many times it makes the push and how far the hand moves, in millimetres.
type Levered struct{ Times, Travel float64 }

// Lever is a nutcracker with its nut and its hand so many millimetres from the hinge, which squeezes the nut by some.
func Lever(hand, nut, squeeze float64) (Levered, Refusal) {
	switch {
	case hand <= 0:
		return Levered{}, Refusal{ToHand, "A hand at the hinge has no arm to push with."}
	case nut <= 0:
		return Levered{}, Refusal{ToNut, "A nut at the hinge has no arm: there is nothing to divide by."}
	case squeeze < 0:
		return Levered{}, Refusal{Squeeze, "A squeeze below nothing is no squeeze."}
	}
	return Levered{Times: hand / nut, Travel: squeeze * hand / nut}, Refusal{}
}

// Pressure is a force in newtons on an area in square millimetres, in megapascals. spot is what the page calls the
// area.
func Pressure(force, area float64, spot string) (float64, Refusal) {
	switch {
	case force < 0:
		return 0, Refusal{Force, "A push below nothing is a pull."}
	case area <= 0:
		return 0, Refusal{spot, "A force on no area at all has no pressure to work out."}
	}
	return force / area, Refusal{}
}

// Dried is what is left of some nuts once water has gone and how much of it went, in grams.
type Dried struct{ Left, Gone float64 }

// Drying takes water out of a weight in grams; before and after are its water in a hundred of the wet weight.
func Drying(start, before, after float64) (Dried, Refusal) {
	switch {
	case start < 0:
		return Dried{}, Refusal{Start, "Nothing weighs less than nothing."}
	case before < 0 || before >= hundred:
		return Dried{}, Refusal{WaterBefore, "Of water alone nothing is left to dry."}
	case after < 0:
		return Dried{}, Refusal{WaterAfter, "Less water than none cannot be."}
	case after > before:
		return Dried{}, Refusal{WaterAfter, "That is wetting, not drying: set the second lower."}
	}
	left := start * (hundred - before) / (hundred - after)
	return Dried{Left: left, Gone: start - left}, Refusal{}
}

// Times is how many times over a recipe is made for so many where it is written for some.
func Times(written, want float64) (float64, Refusal) {
	switch {
	case written <= 0:
		return 0, Refusal{Written, "A recipe for nothing cannot be made larger."}
	case want < 0:
		return 0, Refusal{YouWant, "Fewer than none cannot be made."}
	}
	return want / written, Refusal{}
}

// The coldest there is on both scales and what an ounce weighs in grams, exactly.
const (
	Coldest           = -273.15
	ColdestFahrenheit = -459.67
	Ounce             = 28.349523125
)

// Cold refuses a temperature under the coldest there is; setting is the scale it was set on.
func Cold(celsius float64, setting string) Refusal {
	const hair = 1e-9
	if celsius >= Coldest-hair {
		return Refusal{}
	}
	if setting == Fahrenheit {
		return Refusal{setting, "Nothing is colder than -459.67 °F."}
	}
	return Refusal{setting, "Nothing is colder than -273.15 °C."}
}

// Weight refuses one below nothing; setting is the unit it was set in.
func Weight(v float64, setting string) Refusal {
	if v < 0 {
		return Refusal{setting, "Nothing weighs less than nothing."}
	}
	return Refusal{}
}

// Harvest is tonnes in the shell from some hectares, each bearing so many kilograms.
func Harvest(perHectare, hectares float64) (float64, Refusal) {
	switch {
	case perHectare < 0:
		return 0, Refusal{FromHectare, "A harvest below nothing cannot be."}
	case hectares < 0:
		return 0, Refusal{Land, "Land below nothing does not bear: set 0 or more."}
	}
	return perHectare * hectares / thousand, Refusal{}
}
