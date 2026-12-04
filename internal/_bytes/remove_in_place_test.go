package _bytes

import (
	"reflect"
	"testing"
)

func Test_removeInPlace(t *testing.T) {
	type args struct {
		input string
		sep   string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "empty input",
			args: args{
				input: "",
				sep:   " ",
			},
			want: "",
		},
		{
			name: "empty sep",
			args: args{
				input: "123abc",
				sep:   "",
			},
			want: "123abc",
		},
		{
			name: "spaces",
			args: args{
				input: "12 3a bc",
				sep:   " ",
			},
			want: "123abc",
		},
		{
			name: "spaces at the ends",
			args: args{
				input: " 123 abc ",
				sep:   " ",
			},
			want: "123abc",
		},
		{
			name: "2 spaces at the ends",
			args: args{
				input: "  123  abc  ",
				sep:   " ",
			},
			want: "123abc",
		},
		{
			name: "space and dash at the ends",
			args: args{
				input: "- 123- abc- ",
				sep:   "- ",
			},
			want: "123abc",
		},
		{
			name: "space and dash at the ends",
			args: args{
				input: "- 123- abc",
				sep:   "- ",
			},
			want: "123abc",
		},
		{
			name: "space and dash at the ends",
			args: args{
				input: "- 123abc",
				sep:   "- ",
			},
			want: "123abc",
		},
		{
			name: "space and dash at the ends",
			args: args{
				input: "123abc",
				sep:   "- ",
			},
			want: "123abc",
		},
		{
			name: "space and dash at the ends",
			args: args{
				input: "123abc",
				sep:   "-",
			},
			want: "123abc",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RemoveInPlace([]byte(tt.args.input), []byte(tt.args.sep)); !reflect.DeepEqual(got, []byte(tt.want)) {
				t.Errorf("removeInPlace() = %v, want %v", string(got), tt.want)
			}
		})
	}
}
