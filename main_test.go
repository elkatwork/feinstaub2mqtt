package main

import (
	"encoding/json"
	"testing"
)

type parseTestCase struct {
	name     string
	jsonData string
	expect   SensorData
	wantErr  bool
}

func TestSensorDataParsing(t *testing.T) {
	tests := []parseTestCase{
		{
			name:     "All fields present",
			jsonData: `{"sensordatavalues":[{"value_type":"temperature","value":"22.5"},{"value_type":"humidity","value":"40.1"},{"value_type":"SDS_P2","value":"12.3"},{"value_type":"SDS_P1","value":"20.5"}]}`,
			expect:   SensorData{Temperature: 22.5, Humidity: 40.1, PM25: 12.3, PM10: 20.5},
			wantErr:  false,
		},
		{
			name:     "Missing optional fields",
			jsonData: `{"sensordatavalues":[{"value_type":"temperature","value":"18.0"}]}`,
			expect:   SensorData{Temperature: 18.0},
			wantErr:  false,
		},
		{
			name:     "Extra unknown value_type",
			jsonData: `{"sensordatavalues":[{"value_type":"temperature","value":"21.0"},{"value_type":"foo","value":"123"}]}`,
			expect:   SensorData{Temperature: 21.0},
			wantErr:  false,
		},
		{
			name:     "Empty sensordatavalues",
			jsonData: `{"sensordatavalues":[]}`,
			expect:   SensorData{},
			wantErr:  false,
		},
		{
			name:     "Invalid type",
			jsonData: `{"sensordatavalues":[{"value_type":"temperature","value":"hot"}]}`,
			expect:   SensorData{},
			wantErr:  false, // parseLuftdatenPayload ignores invalid floats
		},
		{
			name:     "Malformed JSON",
			jsonData: `{"sensordatavalues":[{"value_type":"temperature","value":"22.5"}`,
			expect:   SensorData{},
			wantErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var payload LuftdatenPayload
			err := json.Unmarshal([]byte(tc.jsonData), &payload)
			if tc.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			got := parseLuftdatenPayload(&payload)
			if got != tc.expect {
				t.Errorf("parsed result mismatch:\n got:  %+v\n want: %+v", got, tc.expect)
			}
		})
	}
}
