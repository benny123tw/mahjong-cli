package play

import "testing"

func TestTierFor(t *testing.T) {
	tests := []struct {
		name         string
		width        int
		height       int
		ascii        bool
		wantTier     Tier
		wantTooSmall bool
	}{
		// Floor tier (Unicode mode)
		{"floor min unicode", 60, 20, false, TierFloor, false},
		{"floor mid unicode", 70, 22, false, TierFloor, false},
		// Default tier
		{"default min unicode", 80, 24, false, TierDefault, false},
		{"default 100x24 height clamps to default", 100, 24, false, TierDefault, false},
		{"default 200x24 wide but short", 200, 24, false, TierDefault, false},
		// Expanded tier
		{"expanded min", 100, 30, false, TierExpanded, false},
		{"expanded 110x32", 110, 32, false, TierExpanded, false},
		{"expanded 120x30 height clamps below max", 120, 30, false, TierExpanded, false},
		// Max tier
		{"max min", 120, 36, false, TierMax, false},
		{"max wide", 200, 50, false, TierMax, false},
		// Sub-floor
		{"below width", 59, 30, false, TierFloor, true},
		{"below height", 80, 19, false, TierFloor, true},
		{"both below", 50, 10, false, TierFloor, true},
		// ASCII mode floor at 64x24
		{"ascii floor 60x20 too small", 60, 20, true, TierFloor, true},
		{"ascii floor 64x24 met", 64, 24, true, TierFloor, false},
		{"ascii floor 63x24 too small width", 63, 24, true, TierFloor, true},
		{"ascii floor 64x23 too small height", 64, 23, true, TierFloor, true},
		{"ascii default 80x24", 80, 24, true, TierDefault, false},
		{"ascii expanded 100x30", 100, 30, true, TierExpanded, false},
		{"ascii max 120x36", 120, 36, true, TierMax, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tier, ok := tierFor(tt.width, tt.height, tt.ascii)
			if tt.wantTooSmall {
				if ok {
					t.Errorf("tierFor(%d, %d, %v) = (%v, true), want too-small (ok=false)",
						tt.width, tt.height, tt.ascii, tier)
				}
				return
			}
			if !ok {
				t.Errorf("tierFor(%d, %d, %v) reported too-small, want tier=%v",
					tt.width, tt.height, tt.ascii, tt.wantTier)
				return
			}
			if tier != tt.wantTier {
				t.Errorf("tierFor(%d, %d, %v) = %v, want %v",
					tt.width, tt.height, tt.ascii, tier, tt.wantTier)
			}
		})
	}
}

func TestZoneWidths(t *testing.T) {
	tests := []struct {
		name       string
		tier       Tier
		ascii      bool
		wantKami   int
		wantCentre int
		wantShimo  int
	}{
		{"floor", TierFloor, false, 23, 14, 23},
		{"default", TierDefault, false, 20, 36, 20},
		{"expanded", TierExpanded, false, 28, 40, 28},
		{"max", TierMax, false, 32, 48, 32},
		{"ascii floor", TierFloor, true, 24, 16, 24},
		{"ascii default", TierDefault, true, 24, 32, 24},
		{"ascii expanded", TierExpanded, true, 32, 36, 32},
		{"ascii max", TierMax, true, 40, 40, 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kami, centre, shimo := zoneWidths(tt.tier, tt.ascii)
			if kami != tt.wantKami || centre != tt.wantCentre || shimo != tt.wantShimo {
				t.Errorf("zoneWidths(%v, %v) = (%d, %d, %d), want (%d, %d, %d)",
					tt.tier, tt.ascii, kami, centre, shimo,
					tt.wantKami, tt.wantCentre, tt.wantShimo)
			}
			minWidth, _ := tierMinSize(tt.tier, tt.ascii)
			if sum := kami + centre + shimo; sum > minWidth {
				t.Errorf("zoneWidths(%v, %v) sum %d > tier min width %d",
					tt.tier, tt.ascii, sum, minWidth)
			}
			tileWidth := UnicodeRenderer{}.Width()
			if tt.ascii {
				tileWidth = ASCIIPondRenderer{}.Width()
			}
			if row := pondTilesPerRow(tt.tier) * tileWidth; row > min(kami, shimo) {
				t.Errorf("a pond row of %d columns breaks in zones of %d and %d",
					row, kami, shimo)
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
	tests := []struct {
		name  string
		ascii bool
		wantW int
		wantH int
	}{
		{"unicode", false, 60, 20},
		{"ascii", true, 64, 24},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, h := minSize(tt.ascii)
			if w != tt.wantW || h != tt.wantH {
				t.Errorf("minSize(%v) = (%d, %d), want (%d, %d)",
					tt.ascii, w, h, tt.wantW, tt.wantH)
			}
		})
	}
}
