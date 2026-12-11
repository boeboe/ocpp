package profiles_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/profiles/ocpp16"
	"github.com/seanlee0923/ocpp/profiles/ocpp201"
	"github.com/seanlee0923/ocpp/profiles/ocpp21"
	"github.com/seanlee0923/ocpp/protocol"
)

// Every wrapper must carry the messages of the action it is named after, and
// every Call must be gated by registration.
func TestProfileWrappersMatchTheirAction(t *testing.T) {
	old, err := ocpp16.NewProfile(csms.NewRouter())
	if err != nil {
		t.Fatal(err)
	}
	middle, err := ocpp201.NewProfile(csms.NewRouter())
	if err != nil {
		t.Fatal(err)
	}
	latest, err := ocpp21.NewProfile(csms.NewRouter())
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name      string
		profile   any
		notBooted error
	}{
		{"OCPP 1.6", old, ocpp16.ErrNotBooted},
		{"OCPP 2.0.1", middle, ocpp201.ErrNotBooted},
		{"OCPP 2.1", latest, ocpp21.ErrNotBooted},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := reflect.ValueOf(test.profile)
			for i := 0; i < value.NumMethod(); i++ {
				name := value.Type().Method(i).Name
				method := value.Method(i)
				if action, ok := strings.CutPrefix(name, "Call"); ok {
					request, confirmation := method.Type().In(2), method.Type().Out(0)
					assertAction(t, name, request, action)
					if want := strings.TrimSuffix(request.Name(), "Request") + "Confirmation"; confirmation.Name() != want {
						t.Errorf("%s returns %s, want %s", name, confirmation.Name(), want)
					}
					results := method.Call([]reflect.Value{
						reflect.ValueOf(context.Background()),
						reflect.ValueOf((*csms.Session)(nil)),
						reflect.Zero(request),
					})
					if err, _ := results[1].Interface().(error); !errors.Is(err, test.notBooted) {
						t.Errorf("%s without a session: error = %v, want ErrNotBooted", name, err)
					}
				} else if action, ok := strings.CutPrefix(name, "Handle"); ok {
					handler := method.Type().In(0)
					assertAction(t, name, handler.In(2), strings.TrimSuffix(action, "After"))
				}
			}
		})
	}
}

func assertAction(t *testing.T, wrapper string, request reflect.Type, action string) {
	t.Helper()
	payload, ok := reflect.Zero(request).Interface().(protocol.Payload)
	if !ok {
		t.Errorf("%s: %s is not a payload", wrapper, request)
		return
	}
	if payload.ActionName() != action {
		t.Errorf("%s takes a %s request", wrapper, payload.ActionName())
	}
}

// Every 2.0.1 action also exists in 2.1, so its wrappers must too.
func TestOCPP21WrapsEverythingOCPP201Does(t *testing.T) {
	inbound201, after201, outbound201 := wrapperNames(reflect.TypeOf((*ocpp201.Profile)(nil)))
	inbound21, after21, outbound21 := wrapperNames(reflect.TypeOf((*ocpp21.Profile)(nil)))
	for kind, names := range map[string]struct{ old, new []string }{
		"Handle":      {inbound201, inbound21},
		"HandleAfter": {after201, after21},
		"Call":        {outbound201, outbound21},
	} {
		have := make(map[string]bool)
		for _, name := range names.new {
			have[name] = true
		}
		for _, name := range names.old {
			if !have[name] {
				t.Errorf("%s %s is wrapped for 2.0.1 but not 2.1", kind, name)
			}
		}
	}
}
