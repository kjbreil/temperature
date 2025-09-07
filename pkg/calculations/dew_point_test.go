package calculations

import (
	"reflect"
	"testing"

	"github.com/kjbreil/temperature/pkg/temp"
)

func TestDewPoint(t *testing.T) {
	type args struct {
		temperature      temp.Temp
		relativeHumidity float64
	}
	tests := []struct {
		name string
		args args
		want temp.Temp
	}{
		{name: "10C 65%", args: args{temperature: temp.Celsius(10), relativeHumidity: 65}, want: temp.Celsius(3.733)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DewPoint(tt.args.temperature, tt.args.relativeHumidity); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DewPoint() = %v, want %v", got, tt.want)
			}
		})
	}
}
