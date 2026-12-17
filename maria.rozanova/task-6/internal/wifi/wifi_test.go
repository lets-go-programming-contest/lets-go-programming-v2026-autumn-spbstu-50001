package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifiapi "github.com/mdlayher/wifi"
	wifiservice "github.com/mrzls/lets-go-programming-v2026-autumn-spbstu-50001/maria.rozanova/task-6/internal/wifi"
	"github.com/stretchr/testify/require"
)

var errConnection = errors.New("connection failed")

type mockWiFi struct {
	interfaces []*wifiapi.Interface
	err        error
}

func (m mockWiFi) Interfaces() ([]*wifiapi.Interface, error) {
	return m.interfaces, m.err
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifiapi.Interface
		err        error
		want       []string
		wantErr    bool
	}{
		{
			name: "interfaces found",
			interfaces: []*wifiapi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name: "no interfaces",
			want: []string{},
		},
		{
			name:    "interfaces error",
			err:     errConnection,
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := wifiservice.New(mockWiFi{
				interfaces: test.interfaces,
				err:        test.err,
			})

			got, err := service.GetNames()

			if test.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.want, got)
			}
		})
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifiapi.Interface
		err        error
		want       []net.HardwareAddr
		wantErr    bool
	}{
		{
			name: "addresses found",
			interfaces: []*wifiapi.Interface{
				{HardwareAddr: net.HardwareAddr{0, 1, 2, 3, 4, 5}},
				{HardwareAddr: net.HardwareAddr{6, 7, 8, 9, 10, 11}},
			},
			want: []net.HardwareAddr{
				{0, 1, 2, 3, 4, 5},
				{6, 7, 8, 9, 10, 11},
			},
		},
		{
			name: "no addresses",
			want: []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			err:     errConnection,
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := wifiservice.New(mockWiFi{
				interfaces: test.interfaces,
				err:        test.err,
			})

			got, err := service.GetAddresses()

			if test.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, test.want, got)
			}
		})
	}
}
