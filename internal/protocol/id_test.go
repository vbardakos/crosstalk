package protocol

import (
	"testing"
)

func TestParseID(t *testing.T) {
	tests := []struct {
		name    string
		raw     any
		want    rID
		wantErr bool
		errno   int
	}{
		{
			name: "type f64",
			raw:  float64(10.0),
			want: rID{value: int64(10)},
		},
		{
			name: "type string",
			raw:  "hello world",
			want: rID{value: "hello world"},
		},
		{
			name:    "nil error",
			raw:     nil,
			want:    rID{value: nil},
			wantErr: true,
			errno:   ParseError.Code,
		},
		{
			name:    "invalid float error",
			raw:     10.2,
			want:    rID{value: 10.2},
			wantErr: true,
			errno:   ParseError.Code,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := parseID(tt.raw)

			if gotErr != nil && !tt.wantErr {
				t.Errorf("NewID() failed: %v", gotErr)
			}

			if gotErr == nil && tt.wantErr {
				t.Fatal("NewID() succeeded unexpectedly")
			}

			if tt.wantErr {
				switch err := gotErr.(type) {
				case ResponseError:
					if err.Code != tt.errno {
						t.Errorf("ErrCode = %d, want %d", err.Code, tt.errno)
					}
				default:
					t.Errorf("Unexpected error type %#v", err)
				}
				return
			}

			if got != tt.want {
				t.Errorf("NewID() = %v, want %v", got, tt.want)
			}
		})
	}
}
