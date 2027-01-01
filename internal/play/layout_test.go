package play

import (
	"slices"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/benny123tw/mahjong-cli/internal/riichi/tile"
)

func TestTierFor(t *testing.T) {
	tests := []struct {
		name         string
		width        int
		height       int
		wantTier     Tier
		wantTooSmall bool
	}{
		// Floor tier
		{"floor min", 64, 24, TierFloor, false},
		{"floor 79x40 narrow but tall", 79, 40, TierFloor, false},
		// Default tier
		{"default min", 80, 24, TierDefault, false},
		{"default 100x24 height clamps to default", 100, 24, TierDefault, false},
		{"default 200x24 wide but short", 200, 24, TierDefault, false},
		// Expanded tier
		{"expanded min", 100, 30, TierExpanded, false},
		{"expanded 110x32", 110, 32, TierExpanded, false},
		{"expanded 120x30 height clamps below max", 120, 30, TierExpanded, false},
		// Max tier
		{"max min", 120, 36, TierMax, false},
		{"max wide", 200, 50, TierMax, false},
		// Sub-floor
		{"below width", 63, 30, TierFloor, true},
		{"below height", 80, 23, TierFloor, true},
		{"both below", 50, 10, TierFloor, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tier, ok := tierFor(tt.width, tt.height)
			if tt.wantTooSmall {
				if ok {
					t.Errorf("tierFor(%d, %d) = (%v, true), want too-small (ok=false)",
						tt.width, tt.height, tier)
				}
				return
			}
			if !ok {
				t.Errorf("tierFor(%d, %d) reported too-small, want tier=%v",
					tt.width, tt.height, tt.wantTier)
				return
			}
			if tier != tt.wantTier {
				t.Errorf("tierFor(%d, %d) = %v, want %v",
					tt.width, tt.height, tier, tt.wantTier)
			}
		})
	}
}

func TestZoneWidths(t *testing.T) {
	tests := []struct {
		name       string
		tier       Tier
		wantSide   int
		wantCentre int
	}{
		{"floor", TierFloor, 24, 16},
		{"default", TierDefault, 24, 32},
		{"expanded", TierExpanded, 32, 36},
		{"max", TierMax, 40, 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			side, centre := zoneWidths(tt.tier)
			if side != tt.wantSide || centre != tt.wantCentre {
				t.Errorf("zoneWidths(%v) = (%d, %d), want (%d, %d)",
					tt.tier, side, centre, tt.wantSide, tt.wantCentre)
			}
			minWidth, _ := tierMinSize(tt.tier)
			if sum := side + centre + side; sum > minWidth {
				t.Errorf("the zones of %v have %d columns, the tier has %d",
					tt.tier, sum, minWidth)
			}
			for _, r := range renderers {
				pond := slices.Repeat([]tile.Tile{tile.New(tile.M1)}, pondTilesPerRow(tt.tier))
				if row := lipgloss.Width(
					Model{renderer: r}.renderPondZone(pond, len(pond)),
				); row > side {
					t.Errorf("%T: a pond row of %d columns breaks in a zone of %d", r, row, side)
				}
			}
		})
	}
}

func TestPondTilesPerRow(t *testing.T) {
	tests := []struct {
		name string
		tier Tier
		want int
	}{
		{"floor", TierFloor, 6},
		{"default", TierDefault, 6},
		{"expanded", TierExpanded, 8},
		{"max", TierMax, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pondTilesPerRow(tt.tier); got != tt.want {
				t.Errorf("pondTilesPerRow(%v) = %d, want %d", tt.tier, got, tt.want)
			}
		})
	}
}

func TestMinSize(t *testing.T) {
	if w, h := minSize(); w != 64 || h != 24 {
		t.Errorf("minSize() = (%d, %d), want (64, 24)", w, h)
	}
}
