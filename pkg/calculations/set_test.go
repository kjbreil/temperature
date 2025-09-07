package calculations

import (
	"math"
	"testing"

	"github.com/kjbreil/temperature/pkg/temp"
	"github.com/kjbreil/temperature/pkg/unit"
)

func TestThermal_SET(t1 *testing.T) {
	unit.Multiple = 1000
	type args struct {
		Kelvin   float64
		Humidity float64
	}
	tests := []struct {
		name    string
		args    args
		want    float64
		wantErr bool
	}{
		{name: "Temp 50f Humidity: 5", args: args{Kelvin: 283.150, Humidity: 5}, want: 8.300, wantErr: false},
		{name: "Temp 50f Humidity: 10", args: args{Kelvin: 283.150, Humidity: 10}, want: 8.300, wantErr: false},
		{name: "Temp 50f Humidity: 15", args: args{Kelvin: 283.150, Humidity: 15}, want: 8.300, wantErr: false},
		{name: "Temp 50f Humidity: 20", args: args{Kelvin: 283.150, Humidity: 20}, want: 8.400, wantErr: false},
		{name: "Temp 50f Humidity: 25", args: args{Kelvin: 283.150, Humidity: 25}, want: 8.400, wantErr: false},
		{name: "Temp 50f Humidity: 30", args: args{Kelvin: 283.150, Humidity: 30}, want: 8.400, wantErr: false},
		{name: "Temp 50f Humidity: 35", args: args{Kelvin: 283.150, Humidity: 35}, want: 8.400, wantErr: false},
		{name: "Temp 50f Humidity: 40", args: args{Kelvin: 283.150, Humidity: 40}, want: 8.500, wantErr: false},
		{name: "Temp 50f Humidity: 45", args: args{Kelvin: 283.150, Humidity: 45}, want: 8.500, wantErr: false},
		{name: "Temp 50f Humidity: 50", args: args{Kelvin: 283.150, Humidity: 50}, want: 8.500, wantErr: false},
		{name: "Temp 50f Humidity: 55", args: args{Kelvin: 283.150, Humidity: 55}, want: 8.600, wantErr: false},
		{name: "Temp 50f Humidity: 60", args: args{Kelvin: 283.150, Humidity: 60}, want: 8.600, wantErr: false},
		{name: "Temp 50f Humidity: 65", args: args{Kelvin: 283.150, Humidity: 65}, want: 8.600, wantErr: false},
		{name: "Temp 50f Humidity: 70", args: args{Kelvin: 283.150, Humidity: 70}, want: 8.600, wantErr: false},
		{name: "Temp 50f Humidity: 75", args: args{Kelvin: 283.150, Humidity: 75}, want: 8.700, wantErr: false},
		{name: "Temp 50f Humidity: 80", args: args{Kelvin: 283.150, Humidity: 80}, want: 8.700, wantErr: false},
		{name: "Temp 50f Humidity: 85", args: args{Kelvin: 283.150, Humidity: 85}, want: 8.700, wantErr: false},
		{name: "Temp 50f Humidity: 90", args: args{Kelvin: 283.150, Humidity: 90}, want: 8.800, wantErr: false},
		{name: "Temp 50f Humidity: 95", args: args{Kelvin: 283.150, Humidity: 95}, want: 8.800, wantErr: false},
		{name: "Temp 55f Humidity: 5", args: args{Kelvin: 285.928, Humidity: 5}, want: 11.100, wantErr: false},
		{name: "Temp 55f Humidity: 10", args: args{Kelvin: 285.928, Humidity: 10}, want: 11.200, wantErr: false},
		{name: "Temp 55f Humidity: 15", args: args{Kelvin: 285.928, Humidity: 15}, want: 11.200, wantErr: false},
		{name: "Temp 55f Humidity: 20", args: args{Kelvin: 285.928, Humidity: 20}, want: 11.200, wantErr: false},
		{name: "Temp 55f Humidity: 25", args: args{Kelvin: 285.928, Humidity: 25}, want: 11.300, wantErr: false},
		{name: "Temp 55f Humidity: 30", args: args{Kelvin: 285.928, Humidity: 30}, want: 11.300, wantErr: false},
		{name: "Temp 55f Humidity: 35", args: args{Kelvin: 285.928, Humidity: 35}, want: 11.400, wantErr: false},
		{name: "Temp 55f Humidity: 40", args: args{Kelvin: 285.928, Humidity: 40}, want: 11.400, wantErr: false},
		{name: "Temp 55f Humidity: 45", args: args{Kelvin: 285.928, Humidity: 45}, want: 11.400, wantErr: false},
		{name: "Temp 55f Humidity: 50", args: args{Kelvin: 285.928, Humidity: 50}, want: 11.500, wantErr: false},
		{name: "Temp 55f Humidity: 55", args: args{Kelvin: 285.928, Humidity: 55}, want: 11.500, wantErr: false},
		{name: "Temp 55f Humidity: 60", args: args{Kelvin: 285.928, Humidity: 60}, want: 11.500, wantErr: false},
		{name: "Temp 55f Humidity: 65", args: args{Kelvin: 285.928, Humidity: 65}, want: 11.600, wantErr: false},
		{name: "Temp 55f Humidity: 70", args: args{Kelvin: 285.928, Humidity: 70}, want: 11.600, wantErr: false},
		{name: "Temp 55f Humidity: 75", args: args{Kelvin: 285.928, Humidity: 75}, want: 11.600, wantErr: false},
		{name: "Temp 55f Humidity: 80", args: args{Kelvin: 285.928, Humidity: 80}, want: 11.700, wantErr: false},
		{name: "Temp 55f Humidity: 85", args: args{Kelvin: 285.928, Humidity: 85}, want: 11.700, wantErr: false},
		{name: "Temp 55f Humidity: 90", args: args{Kelvin: 285.928, Humidity: 90}, want: 11.700, wantErr: false},
		{name: "Temp 55f Humidity: 95", args: args{Kelvin: 285.928, Humidity: 95}, want: 11.800, wantErr: false},
		{name: "Temp 60f Humidity: 5", args: args{Kelvin: 288.706, Humidity: 5}, want: 14.000, wantErr: false},
		{name: "Temp 60f Humidity: 10", args: args{Kelvin: 288.706, Humidity: 10}, want: 14.100, wantErr: false},
		{name: "Temp 60f Humidity: 15", args: args{Kelvin: 288.706, Humidity: 15}, want: 14.100, wantErr: false},
		{name: "Temp 60f Humidity: 20", args: args{Kelvin: 288.706, Humidity: 20}, want: 14.100, wantErr: false},
		{name: "Temp 60f Humidity: 25", args: args{Kelvin: 288.706, Humidity: 25}, want: 14.200, wantErr: false},
		{name: "Temp 60f Humidity: 30", args: args{Kelvin: 288.706, Humidity: 30}, want: 14.200, wantErr: false},
		{name: "Temp 60f Humidity: 35", args: args{Kelvin: 288.706, Humidity: 35}, want: 14.300, wantErr: false},
		{name: "Temp 60f Humidity: 40", args: args{Kelvin: 288.706, Humidity: 40}, want: 14.300, wantErr: false},
		{name: "Temp 60f Humidity: 45", args: args{Kelvin: 288.706, Humidity: 45}, want: 14.300, wantErr: false},
		{name: "Temp 60f Humidity: 50", args: args{Kelvin: 288.706, Humidity: 50}, want: 14.400, wantErr: false},
		{name: "Temp 60f Humidity: 55", args: args{Kelvin: 288.706, Humidity: 55}, want: 14.400, wantErr: false},
		{name: "Temp 60f Humidity: 60", args: args{Kelvin: 288.706, Humidity: 60}, want: 14.500, wantErr: false},
		{name: "Temp 60f Humidity: 65", args: args{Kelvin: 288.706, Humidity: 65}, want: 14.500, wantErr: false},
		{name: "Temp 60f Humidity: 70", args: args{Kelvin: 288.706, Humidity: 70}, want: 14.500, wantErr: false},
		{name: "Temp 60f Humidity: 75", args: args{Kelvin: 288.706, Humidity: 75}, want: 14.600, wantErr: false},
		{name: "Temp 60f Humidity: 80", args: args{Kelvin: 288.706, Humidity: 80}, want: 14.600, wantErr: false},
		{name: "Temp 60f Humidity: 85", args: args{Kelvin: 288.706, Humidity: 85}, want: 14.700, wantErr: false},
		{name: "Temp 60f Humidity: 90", args: args{Kelvin: 288.706, Humidity: 90}, want: 14.700, wantErr: false},
		{name: "Temp 60f Humidity: 95", args: args{Kelvin: 288.706, Humidity: 95}, want: 14.700, wantErr: false},
		{name: "Temp 65f Humidity: 5", args: args{Kelvin: 291.483, Humidity: 5}, want: 16.900, wantErr: false},
		{name: "Temp 65f Humidity: 10", args: args{Kelvin: 291.483, Humidity: 10}, want: 16.900, wantErr: false},
		{name: "Temp 65f Humidity: 15", args: args{Kelvin: 291.483, Humidity: 15}, want: 17.000, wantErr: false},
		{name: "Temp 65f Humidity: 20", args: args{Kelvin: 291.483, Humidity: 20}, want: 17.000, wantErr: false},
		{name: "Temp 65f Humidity: 25", args: args{Kelvin: 291.483, Humidity: 25}, want: 17.000, wantErr: false},
		{name: "Temp 65f Humidity: 30", args: args{Kelvin: 291.483, Humidity: 30}, want: 17.100, wantErr: false},
		{name: "Temp 65f Humidity: 35", args: args{Kelvin: 291.483, Humidity: 35}, want: 17.100, wantErr: false},
		{name: "Temp 65f Humidity: 40", args: args{Kelvin: 291.483, Humidity: 40}, want: 17.200, wantErr: false},
		{name: "Temp 65f Humidity: 45", args: args{Kelvin: 291.483, Humidity: 45}, want: 17.200, wantErr: false},
		{name: "Temp 65f Humidity: 50", args: args{Kelvin: 291.483, Humidity: 50}, want: 17.300, wantErr: false},
		{name: "Temp 65f Humidity: 55", args: args{Kelvin: 291.483, Humidity: 55}, want: 17.300, wantErr: false},
		{name: "Temp 65f Humidity: 60", args: args{Kelvin: 291.483, Humidity: 60}, want: 17.400, wantErr: false},
		{name: "Temp 65f Humidity: 65", args: args{Kelvin: 291.483, Humidity: 65}, want: 17.400, wantErr: false},
		{name: "Temp 65f Humidity: 70", args: args{Kelvin: 291.483, Humidity: 70}, want: 17.500, wantErr: false},
		{name: "Temp 65f Humidity: 75", args: args{Kelvin: 291.483, Humidity: 75}, want: 17.500, wantErr: false},
		{name: "Temp 65f Humidity: 80", args: args{Kelvin: 291.483, Humidity: 80}, want: 17.600, wantErr: false},
		{name: "Temp 65f Humidity: 85", args: args{Kelvin: 291.483, Humidity: 85}, want: 17.600, wantErr: false},
		{name: "Temp 65f Humidity: 90", args: args{Kelvin: 291.483, Humidity: 90}, want: 17.700, wantErr: false},
		{name: "Temp 65f Humidity: 95", args: args{Kelvin: 291.483, Humidity: 95}, want: 17.700, wantErr: false},
		{name: "Temp 70f Humidity: 5", args: args{Kelvin: 294.261, Humidity: 5}, want: 19.700, wantErr: false},
		{name: "Temp 70f Humidity: 10", args: args{Kelvin: 294.261, Humidity: 10}, want: 19.700, wantErr: false},
		{name: "Temp 70f Humidity: 15", args: args{Kelvin: 294.261, Humidity: 15}, want: 19.800, wantErr: false},
		{name: "Temp 70f Humidity: 20", args: args{Kelvin: 294.261, Humidity: 20}, want: 19.900, wantErr: false},
		{name: "Temp 70f Humidity: 25", args: args{Kelvin: 294.261, Humidity: 25}, want: 19.900, wantErr: false},
		{name: "Temp 70f Humidity: 30", args: args{Kelvin: 294.261, Humidity: 30}, want: 20.000, wantErr: false},
		{name: "Temp 70f Humidity: 35", args: args{Kelvin: 294.261, Humidity: 35}, want: 20.000, wantErr: false},
		{name: "Temp 70f Humidity: 40", args: args{Kelvin: 294.261, Humidity: 40}, want: 20.100, wantErr: false},
		{name: "Temp 70f Humidity: 45", args: args{Kelvin: 294.261, Humidity: 45}, want: 20.100, wantErr: false},
		{name: "Temp 70f Humidity: 50", args: args{Kelvin: 294.261, Humidity: 50}, want: 20.200, wantErr: false},
		{name: "Temp 70f Humidity: 55", args: args{Kelvin: 294.261, Humidity: 55}, want: 20.200, wantErr: false},
		{name: "Temp 70f Humidity: 60", args: args{Kelvin: 294.261, Humidity: 60}, want: 20.300, wantErr: false},
		{name: "Temp 70f Humidity: 65", args: args{Kelvin: 294.261, Humidity: 65}, want: 20.300, wantErr: false},
		{name: "Temp 70f Humidity: 70", args: args{Kelvin: 294.261, Humidity: 70}, want: 20.400, wantErr: false},
		{name: "Temp 70f Humidity: 75", args: args{Kelvin: 294.261, Humidity: 75}, want: 20.500, wantErr: false},
		{name: "Temp 70f Humidity: 80", args: args{Kelvin: 294.261, Humidity: 80}, want: 20.500, wantErr: false},
		{name: "Temp 70f Humidity: 85", args: args{Kelvin: 294.261, Humidity: 85}, want: 20.600, wantErr: false},
		{name: "Temp 70f Humidity: 90", args: args{Kelvin: 294.261, Humidity: 90}, want: 20.600, wantErr: false},
		{name: "Temp 70f Humidity: 95", args: args{Kelvin: 294.261, Humidity: 95}, want: 20.700, wantErr: false},
		{name: "Temp 75f Humidity: 5", args: args{Kelvin: 297.039, Humidity: 5}, want: 22.500, wantErr: false},
		{name: "Temp 75f Humidity: 10", args: args{Kelvin: 297.039, Humidity: 10}, want: 22.500, wantErr: false},
		{name: "Temp 75f Humidity: 15", args: args{Kelvin: 297.039, Humidity: 15}, want: 22.600, wantErr: false},
		{name: "Temp 75f Humidity: 20", args: args{Kelvin: 297.039, Humidity: 20}, want: 22.700, wantErr: false},
		{name: "Temp 75f Humidity: 25", args: args{Kelvin: 297.039, Humidity: 25}, want: 22.700, wantErr: false},
		{name: "Temp 75f Humidity: 30", args: args{Kelvin: 297.039, Humidity: 30}, want: 22.800, wantErr: false},
		{name: "Temp 75f Humidity: 35", args: args{Kelvin: 297.039, Humidity: 35}, want: 22.900, wantErr: false},
		{name: "Temp 75f Humidity: 40", args: args{Kelvin: 297.039, Humidity: 40}, want: 22.900, wantErr: false},
		{name: "Temp 75f Humidity: 45", args: args{Kelvin: 297.039, Humidity: 45}, want: 23.000, wantErr: false},
		{name: "Temp 75f Humidity: 50", args: args{Kelvin: 297.039, Humidity: 50}, want: 23.000, wantErr: false},
		{name: "Temp 75f Humidity: 55", args: args{Kelvin: 297.039, Humidity: 55}, want: 23.100, wantErr: false},
		{name: "Temp 75f Humidity: 60", args: args{Kelvin: 297.039, Humidity: 60}, want: 23.200, wantErr: false},
		{name: "Temp 75f Humidity: 65", args: args{Kelvin: 297.039, Humidity: 65}, want: 23.300, wantErr: false},
		{name: "Temp 75f Humidity: 70", args: args{Kelvin: 297.039, Humidity: 70}, want: 23.400, wantErr: false},
		{name: "Temp 75f Humidity: 75", args: args{Kelvin: 297.039, Humidity: 75}, want: 23.500, wantErr: false},
		{name: "Temp 75f Humidity: 80", args: args{Kelvin: 297.039, Humidity: 80}, want: 23.700, wantErr: false},
		{name: "Temp 75f Humidity: 85", args: args{Kelvin: 297.039, Humidity: 85}, want: 23.800, wantErr: false},
		{name: "Temp 75f Humidity: 90", args: args{Kelvin: 297.039, Humidity: 90}, want: 24.000, wantErr: false},
		{name: "Temp 75f Humidity: 95", args: args{Kelvin: 297.039, Humidity: 95}, want: 24.100, wantErr: false},
		{name: "Temp 80f Humidity: 5", args: args{Kelvin: 299.817, Humidity: 5}, want: 24.700, wantErr: false},
		{name: "Temp 80f Humidity: 10", args: args{Kelvin: 299.817, Humidity: 10}, want: 24.800, wantErr: false},
		{name: "Temp 80f Humidity: 15", args: args{Kelvin: 299.817, Humidity: 15}, want: 24.900, wantErr: false},
		{name: "Temp 80f Humidity: 20", args: args{Kelvin: 299.817, Humidity: 20}, want: 25.000, wantErr: false},
		{name: "Temp 80f Humidity: 25", args: args{Kelvin: 299.817, Humidity: 25}, want: 25.200, wantErr: false},
		{name: "Temp 80f Humidity: 30", args: args{Kelvin: 299.817, Humidity: 30}, want: 25.300, wantErr: false},
		{name: "Temp 80f Humidity: 35", args: args{Kelvin: 299.817, Humidity: 35}, want: 25.400, wantErr: false},
		{name: "Temp 80f Humidity: 40", args: args{Kelvin: 299.817, Humidity: 40}, want: 25.600, wantErr: false},
		{name: "Temp 80f Humidity: 45", args: args{Kelvin: 299.817, Humidity: 45}, want: 25.800, wantErr: false},
		{name: "Temp 80f Humidity: 50", args: args{Kelvin: 299.817, Humidity: 50}, want: 25.900, wantErr: false},
		{name: "Temp 80f Humidity: 55", args: args{Kelvin: 299.817, Humidity: 55}, want: 26.100, wantErr: false},
		{name: "Temp 80f Humidity: 60", args: args{Kelvin: 299.817, Humidity: 60}, want: 26.400, wantErr: false},
		{name: "Temp 80f Humidity: 65", args: args{Kelvin: 299.817, Humidity: 65}, want: 26.600, wantErr: false},
		{name: "Temp 80f Humidity: 70", args: args{Kelvin: 299.817, Humidity: 70}, want: 26.900, wantErr: false},
		{name: "Temp 80f Humidity: 75", args: args{Kelvin: 299.817, Humidity: 75}, want: 27.200, wantErr: false},
		{name: "Temp 80f Humidity: 80", args: args{Kelvin: 299.817, Humidity: 80}, want: 27.500, wantErr: false},
		{name: "Temp 80f Humidity: 85", args: args{Kelvin: 299.817, Humidity: 85}, want: 27.900, wantErr: false},
		{name: "Temp 80f Humidity: 90", args: args{Kelvin: 299.817, Humidity: 90}, want: 28.300, wantErr: false},
		{name: "Temp 80f Humidity: 95", args: args{Kelvin: 299.817, Humidity: 95}, want: 28.800, wantErr: false},
		{name: "Temp 85f Humidity: 5", args: args{Kelvin: 302.594, Humidity: 5}, want: 26.800, wantErr: false},
		{name: "Temp 85f Humidity: 10", args: args{Kelvin: 302.594, Humidity: 10}, want: 27.000, wantErr: false},
		{name: "Temp 85f Humidity: 15", args: args{Kelvin: 302.594, Humidity: 15}, want: 27.100, wantErr: false},
		{name: "Temp 85f Humidity: 20", args: args{Kelvin: 302.594, Humidity: 20}, want: 27.300, wantErr: false},
		{name: "Temp 85f Humidity: 25", args: args{Kelvin: 302.594, Humidity: 25}, want: 27.500, wantErr: false},
		{name: "Temp 85f Humidity: 30", args: args{Kelvin: 302.594, Humidity: 30}, want: 27.700, wantErr: false},
		{name: "Temp 85f Humidity: 35", args: args{Kelvin: 302.594, Humidity: 35}, want: 28.000, wantErr: false},
		{name: "Temp 85f Humidity: 40", args: args{Kelvin: 302.594, Humidity: 40}, want: 28.200, wantErr: false},
		{name: "Temp 85f Humidity: 45", args: args{Kelvin: 302.594, Humidity: 45}, want: 28.500, wantErr: false},
		{name: "Temp 85f Humidity: 50", args: args{Kelvin: 302.594, Humidity: 50}, want: 28.900, wantErr: false},
		{name: "Temp 85f Humidity: 55", args: args{Kelvin: 302.594, Humidity: 55}, want: 29.200, wantErr: false},
		{name: "Temp 85f Humidity: 60", args: args{Kelvin: 302.594, Humidity: 60}, want: 29.600, wantErr: false},
		{name: "Temp 85f Humidity: 65", args: args{Kelvin: 302.594, Humidity: 65}, want: 30.000, wantErr: false},
		{name: "Temp 85f Humidity: 70", args: args{Kelvin: 302.594, Humidity: 70}, want: 30.500, wantErr: false},
		{name: "Temp 85f Humidity: 75", args: args{Kelvin: 302.594, Humidity: 75}, want: 31.000, wantErr: false},
		{name: "Temp 85f Humidity: 80", args: args{Kelvin: 302.594, Humidity: 80}, want: 31.700, wantErr: false},
		{name: "Temp 85f Humidity: 85", args: args{Kelvin: 302.594, Humidity: 85}, want: 32.300, wantErr: false},
		{name: "Temp 85f Humidity: 90", args: args{Kelvin: 302.594, Humidity: 90}, want: 33.100, wantErr: false},
		{name: "Temp 85f Humidity: 95", args: args{Kelvin: 302.594, Humidity: 95}, want: 34.000, wantErr: false},
		{name: "Temp 90f Humidity: 5", args: args{Kelvin: 305.372, Humidity: 5}, want: 28.700, wantErr: false},
		{name: "Temp 90f Humidity: 10", args: args{Kelvin: 305.372, Humidity: 10}, want: 29.000, wantErr: false},
		{name: "Temp 90f Humidity: 15", args: args{Kelvin: 305.372, Humidity: 15}, want: 29.200, wantErr: false},
		{name: "Temp 90f Humidity: 20", args: args{Kelvin: 305.372, Humidity: 20}, want: 29.500, wantErr: false},
		{name: "Temp 90f Humidity: 25", args: args{Kelvin: 305.372, Humidity: 25}, want: 29.800, wantErr: false},
		{name: "Temp 90f Humidity: 30", args: args{Kelvin: 305.372, Humidity: 30}, want: 30.100, wantErr: false},
		{name: "Temp 90f Humidity: 35", args: args{Kelvin: 305.372, Humidity: 35}, want: 30.500, wantErr: false},
		{name: "Temp 90f Humidity: 40", args: args{Kelvin: 305.372, Humidity: 40}, want: 30.900, wantErr: false},
		{name: "Temp 90f Humidity: 45", args: args{Kelvin: 305.372, Humidity: 45}, want: 31.300, wantErr: false},
		{name: "Temp 90f Humidity: 50", args: args{Kelvin: 305.372, Humidity: 50}, want: 31.800, wantErr: false},
		{name: "Temp 90f Humidity: 55", args: args{Kelvin: 305.372, Humidity: 55}, want: 32.300, wantErr: false},
		{name: "Temp 90f Humidity: 60", args: args{Kelvin: 305.372, Humidity: 60}, want: 32.900, wantErr: false},
		{name: "Temp 90f Humidity: 65", args: args{Kelvin: 305.372, Humidity: 65}, want: 33.600, wantErr: false},
		{name: "Temp 90f Humidity: 70", args: args{Kelvin: 305.372, Humidity: 70}, want: 34.300, wantErr: false},
		{name: "Temp 90f Humidity: 75", args: args{Kelvin: 305.372, Humidity: 75}, want: 35.200, wantErr: false},
		{name: "Temp 90f Humidity: 80", args: args{Kelvin: 305.372, Humidity: 80}, want: 36.100, wantErr: false},
		{name: "Temp 90f Humidity: 85", args: args{Kelvin: 305.372, Humidity: 85}, want: 36.400, wantErr: false},
		{name: "Temp 90f Humidity: 90", args: args{Kelvin: 305.372, Humidity: 90}, want: 37.100, wantErr: false},
		{name: "Temp 90f Humidity: 95", args: args{Kelvin: 305.372, Humidity: 95}, want: 37.800, wantErr: false},
		{name: "Temp 95f Humidity: 5", args: args{Kelvin: 308.150, Humidity: 5}, want: 30.600, wantErr: false},
		{name: "Temp 95f Humidity: 10", args: args{Kelvin: 308.150, Humidity: 10}, want: 30.900, wantErr: false},
		{name: "Temp 95f Humidity: 15", args: args{Kelvin: 308.150, Humidity: 15}, want: 31.200, wantErr: false},
		{name: "Temp 95f Humidity: 20", args: args{Kelvin: 308.150, Humidity: 20}, want: 31.600, wantErr: false},
		{name: "Temp 95f Humidity: 25", args: args{Kelvin: 308.150, Humidity: 25}, want: 32.000, wantErr: false},
		{name: "Temp 95f Humidity: 30", args: args{Kelvin: 308.150, Humidity: 30}, want: 32.400, wantErr: false},
		{name: "Temp 95f Humidity: 35", args: args{Kelvin: 308.150, Humidity: 35}, want: 32.900, wantErr: false},
		{name: "Temp 95f Humidity: 40", args: args{Kelvin: 308.150, Humidity: 40}, want: 33.500, wantErr: false},
		{name: "Temp 95f Humidity: 45", args: args{Kelvin: 308.150, Humidity: 45}, want: 34.100, wantErr: false},
		{name: "Temp 95f Humidity: 50", args: args{Kelvin: 308.150, Humidity: 50}, want: 34.700, wantErr: false},
		{name: "Temp 95f Humidity: 55", args: args{Kelvin: 308.150, Humidity: 55}, want: 35.500, wantErr: false},
		{name: "Temp 95f Humidity: 60", args: args{Kelvin: 308.150, Humidity: 60}, want: 36.300, wantErr: false},
		{name: "Temp 95f Humidity: 65", args: args{Kelvin: 308.150, Humidity: 65}, want: 36.700, wantErr: false},
		{name: "Temp 95f Humidity: 70", args: args{Kelvin: 308.150, Humidity: 70}, want: 37.500, wantErr: false},
		{name: "Temp 95f Humidity: 75", args: args{Kelvin: 308.150, Humidity: 75}, want: 38.300, wantErr: false},
		{name: "Temp 95f Humidity: 80", args: args{Kelvin: 308.150, Humidity: 80}, want: 39.100, wantErr: false},
		{name: "Temp 95f Humidity: 85", args: args{Kelvin: 308.150, Humidity: 85}, want: 39.900, wantErr: false},
		{name: "Temp 95f Humidity: 90", args: args{Kelvin: 308.150, Humidity: 90}, want: 40.600, wantErr: false},
		{name: "Temp 95f Humidity: 95", args: args{Kelvin: 308.150, Humidity: 95}, want: 41.400, wantErr: false},
		{name: "Temp 100f Humidity: 5", args: args{Kelvin: 310.928, Humidity: 5}, want: 32.200, wantErr: false},
		{name: "Temp 100f Humidity: 10", args: args{Kelvin: 310.928, Humidity: 10}, want: 32.600, wantErr: false},
		{name: "Temp 100f Humidity: 15", args: args{Kelvin: 310.928, Humidity: 15}, want: 33.100, wantErr: false},
		{name: "Temp 100f Humidity: 20", args: args{Kelvin: 310.928, Humidity: 20}, want: 33.500, wantErr: false},
		{name: "Temp 100f Humidity: 25", args: args{Kelvin: 310.928, Humidity: 25}, want: 34.100, wantErr: false},
		{name: "Temp 100f Humidity: 30", args: args{Kelvin: 310.928, Humidity: 30}, want: 34.600, wantErr: false},
		{name: "Temp 100f Humidity: 35", args: args{Kelvin: 310.928, Humidity: 35}, want: 35.300, wantErr: false},
		{name: "Temp 100f Humidity: 40", args: args{Kelvin: 310.928, Humidity: 40}, want: 36.000, wantErr: false},
		{name: "Temp 100f Humidity: 45", args: args{Kelvin: 310.928, Humidity: 45}, want: 36.800, wantErr: false},
		{name: "Temp 100f Humidity: 50", args: args{Kelvin: 310.928, Humidity: 50}, want: 37.100, wantErr: false},
		{name: "Temp 100f Humidity: 55", args: args{Kelvin: 310.928, Humidity: 55}, want: 38.000, wantErr: false},
		{name: "Temp 100f Humidity: 60", args: args{Kelvin: 310.928, Humidity: 60}, want: 38.900, wantErr: false},
		{name: "Temp 100f Humidity: 65", args: args{Kelvin: 310.928, Humidity: 65}, want: 39.900, wantErr: false},
		{name: "Temp 100f Humidity: 70", args: args{Kelvin: 310.928, Humidity: 70}, want: 40.800, wantErr: false},
		{name: "Temp 100f Humidity: 75", args: args{Kelvin: 310.928, Humidity: 75}, want: 41.600, wantErr: false},
		{name: "Temp 100f Humidity: 80", args: args{Kelvin: 310.928, Humidity: 80}, want: 42.500, wantErr: false},
		{name: "Temp 100f Humidity: 85", args: args{Kelvin: 310.928, Humidity: 85}, want: 43.400, wantErr: false},
		{name: "Temp 100f Humidity: 90", args: args{Kelvin: 310.928, Humidity: 90}, want: 44.200, wantErr: false},
		{name: "Temp 100f Humidity: 95", args: args{Kelvin: 310.928, Humidity: 95}, want: 45.000, wantErr: false},
	}
	for _, tt := range tests {
		t1.Run(tt.name, func(t1 *testing.T) {
			got := SET(temp.Kelvin(tt.args.Kelvin), tt.args.Humidity, 0.1)
			if math.Abs(got.Celsius-tt.want) > 0.1 {
				t1.Errorf("SET() got = %v, want %v", got.Celsius, tt.want)
			}
		})
	}
}

func TestThermal_SET_OLD(t *testing.T) {
	tests := []struct {
		name             string
		temperature      float64
		relativeHumidity float64
		relativeAirSpeed float64
		expected         float64
		wantErr          bool
	}{
		{
			name:             "comfortable indoor conditions",
			temperature:      22.0,
			relativeHumidity: 50.0,
			relativeAirSpeed: 0.1,
			expected:         22.0,
			wantErr:          false,
		},
		{
			name:             "warm humid conditions",
			temperature:      28.0,
			relativeHumidity: 80.0,
			relativeAirSpeed: 0.1,
			expected:         29.0,
			wantErr:          false,
		},
		{
			name:             "cool dry conditions",
			temperature:      18.0,
			relativeHumidity: 30.0,
			relativeAirSpeed: 0.1,
			expected:         18.0,
			wantErr:          false,
		},
		{
			name:             "high activity conditions",
			temperature:      24.0,
			relativeHumidity: 60.0,
			relativeAirSpeed: 0.5,
			expected:         22.0,
			wantErr:          false,
		},
		{
			name:             "default conditions",
			temperature:      22.0,
			relativeHumidity: 50.0,
			relativeAirSpeed: 0.1,
			expected:         22.0,
			wantErr:          false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SET(temp.Celsius(tt.temperature), tt.relativeHumidity, tt.relativeAirSpeed)
			if math.Abs(got.Celsius-tt.expected) > 3.0 {
				t.Errorf("SET() = %v°C, expected approximately %v°C", got.Celsius, tt.expected)
			}
		})
	}
}

func TestThermal_SET_EdgeCases(t *testing.T) {
	tests := []struct {
		name             string
		temperature      float64
		relativeHumidity float64
		relativeAirSpeed float64
		wantErr          bool
	}{
		{
			name:             "extreme hot conditions",
			temperature:      45.0,
			relativeHumidity: 90.0,
			relativeAirSpeed: 0.1,
			wantErr:          false,
		},
		{
			name:             "extreme cold conditions",
			temperature:      5.0,
			relativeHumidity: 10.0,
			relativeAirSpeed: 0.1,
			wantErr:          false,
		},
		{
			name:             "zero air speed",
			temperature:      22.0,
			relativeHumidity: 50.0,
			relativeAirSpeed: 0.0,
			wantErr:          false,
		},
		{
			name:             "high air speed",
			temperature:      22.0,
			relativeHumidity: 50.0,
			relativeAirSpeed: 2.0,
			wantErr:          false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SET(temp.Celsius(tt.temperature), tt.relativeHumidity, tt.relativeAirSpeed)
			if !tt.wantErr {
				// Check that result is within reasonable bounds
				if got.Celsius < -10.0 || got.Celsius > 60.0 {
					t.Errorf("SET() = %v°C, result outside reasonable bounds (-10°C to 60°C)", got.Celsius)
				}
			}
		})
	}
}

func TestThermal_SET_WithExternalWork(t *testing.T) {
	got := SET(temp.Celsius(22.0), 50.0, 0.1)

	// Should return a reasonable temperature
	if got.Celsius < -10.0 || got.Celsius > 60.0 {
		t.Errorf("SET() = %v°C, result outside reasonable bounds", got.Celsius)
	}
}
