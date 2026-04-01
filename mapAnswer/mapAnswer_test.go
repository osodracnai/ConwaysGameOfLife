package mapAnswer

import "testing"

func TestGameOfLife(t *testing.T) {
	type args struct {
		entrypoint string
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "horizontal",
			args: args{
				entrypoint: "../testdata/horizontal.lif",
			},
		},
		{
			name: "sample",
			args: args{
				entrypoint: "../testdata/sample.lif",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			GameOfLife(tt.args.entrypoint)
		})
	}
}
