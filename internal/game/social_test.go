package game

import "testing"

func TestMaxFriends(t *testing.T) {
	for _, c := range []struct{ level, appel, want int }{
		{1, 0, 3}, {1, 50, 3}, {21, 30, 60}, {101, 30, 300}, {2, 10, 3}, {41, 10, 40},
	} {
		s := &State{Level: c.level, Aptitudes: map[string]int{AppelALAide: c.appel}}
		if got := MaxFriends(s); got != c.want {
			t.Errorf("displayed level %d, appel %d: %d, want %d", c.level-1, c.appel, got, c.want)
		}
	}
}
