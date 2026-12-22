package core

// BoxArms is the set of sides a light box-drawing line leaves its cell
// through. Joining lines that meet in one cell is an OR of their arms:
// BoxRune(ArmUp|ArmDown|ArmRight) is ├.
type BoxArms uint8

const (
	ArmUp BoxArms = 1 << iota
	ArmDown
	ArmLeft
	ArmRight
)

var boxArmsOf = map[rune]BoxArms{
	'─': ArmLeft | ArmRight,
	'│': ArmUp | ArmDown,
	'┌': ArmDown | ArmRight,
	'┐': ArmDown | ArmLeft,
	'└': ArmUp | ArmRight,
	'┘': ArmUp | ArmLeft,
	'├': ArmUp | ArmDown | ArmRight,
	'┤': ArmUp | ArmDown | ArmLeft,
	'┬': ArmDown | ArmLeft | ArmRight,
	'┴': ArmUp | ArmLeft | ArmRight,
	'┼': ArmUp | ArmDown | ArmLeft | ArmRight,
}

var boxRuneOf = func() map[BoxArms]rune {
	m := make(map[BoxArms]rune, len(boxArmsOf))
	for r, a := range boxArmsOf {
		m[a] = r
	}
	return m
}()

// BoxArmsOf returns the arms of r, or zero when r is not one of the light
// box-drawing lines, corners, tees or the cross.
func BoxArmsOf(r rune) BoxArms { return boxArmsOf[r] }

// BoxRune returns the light box-drawing rune with exactly arms. A single arm
// is a line ending in the cell, drawn as the straight line along it. Zero
// arms, or arms with bits outside ArmUp|ArmDown|ArmLeft|ArmRight, have no
// rune and return 0.
func BoxRune(arms BoxArms) rune {
	switch arms {
	case ArmUp, ArmDown:
		arms = ArmUp | ArmDown
	case ArmLeft, ArmRight:
		arms = ArmLeft | ArmRight
	}
	return boxRuneOf[arms]
}
