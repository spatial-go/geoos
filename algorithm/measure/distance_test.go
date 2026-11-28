package measure

import (
	"math"
	"testing"

	"github.com/spatial-go/geoos/algorithm/matrix"
)

func TestSpheroidDistance(t *testing.T) {
	const metresPerDegree = R * math.Pi / 180
	point := matrix.Matrix{37.622326727937677, 55.75513948864943}
	line0 := matrix.LineMatrix{{116.40495300292967, 39.926785883895654}, {116.3975715637207, 39.9295502919}}
	line1 := matrix.LineMatrix{{116.37310981750488, 39.92099342895789}, {116.39928817749023, 39.9174387253541}}

	tests := []struct {
		name      string
		from, to  matrix.Steric
		want      float64
		tolerance float64 // metres
	}{
		{"points", matrix.Matrix{12, 15}, matrix.Matrix{13, 15}, 107405.96007597733, 1e-6},
		{"lines", line0, line1, 1147.420777283722, 0},
		{"coincident", point, point, 0, 0},
		{"nearby", matrix.Matrix{0, 0}, matrix.Matrix{1e-8, 0}, 1e-8 * metresPerDegree, 1e-9},
		{"antipodal", point, matrix.Matrix{point[0] - 180, -point[1]}, math.Pi * R, 1e-6},
		{"nearly antipodal", matrix.Matrix{0, 0}, matrix.Matrix{180 - 1e-8, 0}, (180 - 1e-8) * metresPerDegree, 1e-6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SpheroidDistance(tt.from, tt.to)
			if math.IsNaN(got) || math.Abs(got-tt.want) > tt.tolerance {
				t.Errorf("SpheroidDistance() = %v, want %v ± %v metres", got, tt.want, tt.tolerance)
			}
		})
	}
}

func TestMercatorDistance(t *testing.T) {
	type args struct {
		dis float64
		lat float64
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{name: "test lat=0 MercatorDistance", args: args{dis: 1, lat: 0}, want: 1},
		{name: "test lat=18.2454 MercatorDistance", args: args{dis: 1, lat: 18.2454}, want: 1.0529348778624306},
		{name: "test lat=39.886051 MercatorDistance", args: args{dis: 1, lat: 39.886051}, want: 1.3032230353739989},
		{name: "test lat=52.987939 MercatorDistance", args: args{dis: 1, lat: 52.987939}, want: 1.6611523970517712},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MercatorDistance(tt.args.dis, tt.args.lat); got != tt.want {
				t.Errorf("MercatorDistance() = %v, want %v", got, tt.want)
			}
		})
	}
}
