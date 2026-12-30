/*
Copyright 2026 The polarpoint.io authors.
*/

package clients

import (
	"reflect"
	"testing"
)

func TestProviderConfiguration(t *testing.T) {
	cases := map[string]struct {
		in      string
		want    map[string]any
		wantErr bool
	}{
		"TokenOnly": {
			in:   `{"token":"crsr_x\n"}`,
			want: map[string]any{"token": "crsr_x"},
		},
		"AllKeys": {
			in: `{"token":"t","endpoint":"https://example.test","team_api_key":"a","organization_api_key":"b"}`,
			want: map[string]any{
				"token":                "t",
				"endpoint":             "https://example.test",
				"team_api_key":         "a",
				"organization_api_key": "b",
			},
		},
		"EmptyAndUnknownKeysDropped": {
			in:   `{"token":"t","endpoint":"","other":"x"}`,
			want: map[string]any{"token": "t"},
		},
		"MissingToken": {in: `{"endpoint":"x"}`, wantErr: true},
		"BlankToken":   {in: `{"token":" "}`, wantErr: true},
		"NotJSON":      {in: `token=t`, wantErr: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := providerConfiguration([]byte(tc.in))
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if err == nil && !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
