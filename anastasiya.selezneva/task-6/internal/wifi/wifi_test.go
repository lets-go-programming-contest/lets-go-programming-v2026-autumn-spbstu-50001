package wifi_test

import (
	"bytes"
	"errors"
	"net"
	"slices"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/seleznao/task-6/internal/wifi"
)

var errExpected = errors.New("expected error")

func testInterfaces() []*mdwifi.Interface {
	return []*mdwifi.Interface{
		{Name: "wlan0", HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}},
		{Name: "wlan1", HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}},
	}
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []net.HardwareAddr
		wantErr    bool
	}{
		{
			name:       "success",
			interfaces: testInterfaces(),
			want: []net.HardwareAddr{
				{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
				{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			},
		},
		{name: "no interfaces"},
		{name: "interfaces error", err: errExpected, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.err)

			got, err := wifi.New(handle).GetAddresses()

			if tc.wantErr {
				if !errors.Is(err, errExpected) {
					t.Fatalf("expected error %v, got %v", errExpected, err)
				}

				if got != nil {
					t.Fatalf("addresses must be nil, got %v", got)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !slices.EqualFunc(got, tc.want, func(a, b net.HardwareAddr) bool { return bytes.Equal(a, b) }) {
				t.Fatalf("expected addresses %v, got %v", tc.want, got)
			}
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []string
		wantErr    bool
	}{
		{name: "success", interfaces: testInterfaces(), want: []string{"wlan0", "wlan1"}},
		{name: "no interfaces"},
		{name: "interfaces error", err: errExpected, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.err)

			got, err := wifi.New(handle).GetNames()

			if tc.wantErr {
				if !errors.Is(err, errExpected) {
					t.Fatalf("expected error %v, got %v", errExpected, err)
				}

				if got != nil {
					t.Fatalf("names must be nil, got %v", got)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !slices.Equal(got, tc.want) {
				t.Fatalf("expected names %v, got %v", tc.want, got)
			}
		})
	}
}
