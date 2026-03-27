package config

import "testing"

func Test_parser(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{
			name: "valid positive number",
			s:    "12345",
			want: 12345,
		},
		{
			name: "valid zero",
			s:    "0",
			want: 0,
		},
		{
			name: "valid negative number",
			s:    "-100",
			want: -100,
		},
		{
			name: "empty string returns 0",
			s:    "",
			want: 0,
		},
		{
			name: "invalid string returns 0",
			s:    "abc",
			want: 0,
		},
		{
			name: "float string returns 0",
			s:    "12.34",
			want: 0,
		},
		{
			name: "string with spaces returns 0",
			s:    " 123 ",
			want: 0,
		},
		{
			name: "large number",
			s:    "999999999",
			want: 999999999,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parser(tt.s); got != tt.want {
				t.Errorf("parser() = %v, want %v", got, tt.want)
			}
		})
	}
}
