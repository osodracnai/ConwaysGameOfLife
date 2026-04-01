package main

import (
	"reflect"
	"testing"
)

// Note: put your .lif files in a testdata/ folder
func TestBuildInitialState_FromFile(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		filepath string
		want     [][]int64
	}{
		{
			name:     "horizontal line centered",
			size:     5,
			filepath: "testdata/horizontal.lif",
			want: [][]int64{
				{0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0},
				{0, 1, 1, 1, 0},
				{0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0},
			},
		},
		{
			name:     "single.lif cell centered",
			size:     5,
			filepath: "testdata/single.lif",
			want: [][]int64{
				{0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0},
				{0, 0, 1, 0, 0},
				{0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0},
			},
		},
		{
			name:     "vertical line centered",
			size:     5,
			filepath: "testdata/vertical.lif",
			want: [][]int64{
				{0, 0, 0, 0, 0},
				{0, 0, 1, 0, 0},
				{0, 0, 1, 0, 0},
				{0, 0, 1, 0, 0},
				{0, 0, 0, 0, 0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			coordsX, coordsY, err := fileParser(tt.filepath)
			if err != nil {
				t.Fatalf("fileParser error: %v", err)
			}

			got := BuildInitialState(tt.size, coordsX, coordsY)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("matrix mismatch\n got:\n%s\nwant:\n%s",
					formatGrid(got),
					formatGrid(tt.want),
				)
			}
		})
	}
}
func formatGrid(g [][]int64) string {
	out := ""
	for _, row := range g {
		for _, cell := range row {
			if cell == 1 {
				out += "#"
			} else {
				out += "."
			}
		}
		out += "\n"
	}
	return out
}
