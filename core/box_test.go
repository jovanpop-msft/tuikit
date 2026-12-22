package core

import "testing"

func TestBoxRuneJoinsArms(t *testing.T) {
	// Spelled out rather than read back from the table, so two swapped
	// entries fail here instead of round-tripping each other.
	for _, tc := range []struct {
		r    rune
		arms BoxArms
	}{
		{'─', ArmLeft | ArmRight}, {'│', ArmUp | ArmDown},
		{'┌', ArmDown | ArmRight}, {'┐', ArmDown | ArmLeft},
		{'└', ArmUp | ArmRight}, {'┘', ArmUp | ArmLeft},
		{'├', ArmUp | ArmDown | ArmRight}, {'┤', ArmUp | ArmDown | ArmLeft},
		{'┬', ArmDown | ArmLeft | ArmRight}, {'┴', ArmUp | ArmLeft | ArmRight},
		{'┼', ArmUp | ArmDown | ArmLeft | ArmRight},
	} {
		if got := BoxRune(tc.arms); got != tc.r {
			t.Errorf("BoxRune(%04b) = %q, want %q", tc.arms, got, tc.r)
		}
		if got := BoxArmsOf(tc.r); got != tc.arms {
			t.Errorf("BoxArmsOf(%q) = %04b, want %04b", tc.r, got, tc.arms)
		}
	}
	for _, tc := range []struct {
		arms BoxArms
		want rune
	}{
		{ArmUp, '│'}, {ArmDown, '│'}, {ArmLeft, '─'}, {ArmRight, '─'},
		{0, 0}, {ArmRight << 1, 0}, {ArmUp | ArmRight<<1, 0},
	} {
		if got := BoxRune(tc.arms); got != tc.want {
			t.Errorf("BoxRune(%04b) = %q, want %q", tc.arms, got, tc.want)
		}
	}
	if BoxArmsOf('x') != 0 || BoxArmsOf('═') != 0 || BoxArmsOf('╋') != 0 {
		t.Error("a rune outside the light lines has arms")
	}
}
