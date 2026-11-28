package grid

import (
	"testing"

	"github.com/spatial-go/geoos/space"
)

func TestSquareGrid(t *testing.T) {
	bound := space.Bound{Min: space.Point{1, 1}, Max: space.Point{1.5, 1.5}}
	wantGrids := [][]Grid{
		{
			Grid{
				space.Polygon{
					space.Ring{
						space.Point{0.9801624203929129, 0.980203518223959},
						space.Point{0.9801624203929129, 1.25},
						space.Point{1.25, 1.25},
						space.Point{1.25, 0.980203518223959},
						space.Point{0.9801624203929129, 0.980203518223959},
					},
				},
			},
			Grid{
				space.Polygon{
					space.Ring{
						space.Point{0.9801624203929129, 1.25},
						space.Point{0.9801624203929129, 1.519796481776041},
						space.Point{1.25, 1.519796481776041},
						space.Point{1.25, 1.25},
						space.Point{0.9801624203929129, 1.25},
					},
				},
			},
		},
		{
			Grid{
				space.Polygon{
					space.Ring{
						space.Point{1.25, 0.980203518223959},
						space.Point{1.25, 1.25},
						space.Point{1.519837579607087, 1.25},
						space.Point{1.519837579607087, 0.980203518223959},
						space.Point{1.25, 0.980203518223959},
					},
				},
			},
			Grid{
				space.Polygon{
					space.Ring{
						space.Point{1.25, 1.25},
						space.Point{1.25, 1.519796481776041},
						space.Point{1.519837579607087, 1.519796481776041},
						space.Point{1.519837579607087, 1.25},
						space.Point{1.25, 1.25},
					},
				},
			},
		},
	}

	var cellSize float64 = 30000

	type args struct {
		bound    space.Bound
		cellSize float64
	}
	tests := []struct {
		name      string
		args      args
		wantGrids [][]Grid
	}{
		{name: "squareGrid", args: args{bound: bound, cellSize: cellSize}, wantGrids: wantGrids},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotGrids := SquareGrid(tt.args.bound, tt.args.cellSize)
			assertGridEqual(t, gotGrids, tt.wantGrids)
		})
	}
}

func assertGridEqual(t *testing.T, got, want [][]Grid) {
	t.Helper()
	const tolerance = 1e-11 // degrees
	if len(got) != len(want) {
		t.Fatalf("got %d columns, want %d", len(got), len(want))
	}
	for col, rows := range want {
		if len(got[col]) != len(rows) {
			t.Fatalf("column %d has %d rows, want %d", col, len(got[col]), len(rows))
		}
		for row, cell := range rows {
			geometry := got[col][row].Geometry
			if geometry == nil || !cell.Geometry.EqualsExact(geometry, tolerance) {
				t.Errorf("grid[%d][%d] = %v, want %v", col, row, geometry, cell.Geometry)
			}
		}
	}
}
