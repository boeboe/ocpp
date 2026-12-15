package v16

import (
	"encoding/json"
	"testing"
)

// The OCPP 1.6 schemas give their optional arrays no minItems, so an empty
// array is a valid value: an explicit empty list is written, and a decoded
// one is encoded again as it came. Only a nil slice leaves the member out.
func TestEmptyOptionalArrayIsWritten(t *testing.T) {
	tests := []struct {
		name    string
		payload interface {
			Validate() error
		}
		want string
	}{
		{
			name: "SendLocalList Full with an empty list",
			payload: SendLocalListRequest{ListVersion: 2, UpdateType: SendLocalListRequestUpdateTypeFull,
				LocalAuthorizationList: []SendLocalListRequestLocalAuthorizationListItem{}},
			want: `{"listVersion":2,"localAuthorizationList":[],"updateType":"Full"}`,
		},
		{
			name: "GetConfiguration.conf with no known key",
			payload: GetConfigurationConfirmation{
				ConfigurationKey: []GetConfigurationConfirmationConfigurationKeyItem{}, UnknownKey: []string{"Foo"}},
			want: `{"configurationKey":[],"unknownKey":["Foo"]}`,
		},
		{
			name:    "GetConfiguration.req with an empty key list",
			payload: GetConfigurationRequest{Key: []string{}},
			want:    `{"key":[]}`,
		},
		{
			name:    "StopTransaction with empty transactionData",
			payload: StopTransactionRequest{MeterStop: 1, Timestamp: "2026-01-01T00:00:00Z", TransactionID: 1, TransactionData: []StopTransactionRequestTransactionDataItem{}},
			want:    `{"meterStop":1,"timestamp":"2026-01-01T00:00:00Z","transactionId":1,"transactionData":[]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.payload)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Fatalf("json.Marshal() = %s, want %s", got, tt.want)
			}
			if err := tt.payload.Validate(); err != nil {
				t.Fatalf("Validate() = %v", err)
			}
		})
	}
}

func TestDecodedEmptyArrayIsEncodedAgain(t *testing.T) {
	const in = `{"listVersion":2,"localAuthorizationList":[],"updateType":"Full"}`
	var request SendLocalListRequest
	if err := json.Unmarshal([]byte(in), &request); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != in {
		t.Fatalf("json.Marshal() = %s, want %s", got, in)
	}
}

// A nil slice, the zero value, still leaves the member out, and a non-empty
// list is written as before.
func TestNilOptionalArrayIsLeftOut(t *testing.T) {
	tests := []struct {
		name    string
		payload any
		want    string
	}{
		{"SendLocalList without a list", SendLocalListRequest{ListVersion: 2, UpdateType: SendLocalListRequestUpdateTypeDifferential},
			`{"listVersion":2,"updateType":"Differential"}`},
		{"GetConfiguration.conf without lists", GetConfigurationConfirmation{}, `{}`},
		{"GetConfiguration.req without keys", GetConfigurationRequest{}, `{}`},
		{"SendLocalList with one entry", SendLocalListRequest{ListVersion: 2, UpdateType: SendLocalListRequestUpdateTypeFull,
			LocalAuthorizationList: []SendLocalListRequestLocalAuthorizationListItem{{IDTag: "T1"}}},
			`{"listVersion":2,"localAuthorizationList":[{"idTag":"T1"}],"updateType":"Full"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.payload)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Fatalf("json.Marshal() = %s, want %s", got, tt.want)
			}
		})
	}
}
