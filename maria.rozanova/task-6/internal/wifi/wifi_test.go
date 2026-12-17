package wifi

import (
	"errors"
	"net"
	"testing"

	wifiapi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

type mockWiFi struct {
	interfaces []*wifiapi.Interface
	err        error
}

func (m mockWiFi) Interfaces() ([]*wifiapi.Interface, error) {
	return m.interfaces, m.err
}

func TestGetNames(t *testing.T) {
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
			err:     errors.New("connection failed"),
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := New(mockWiFi{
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
			err:     errors.New("connection failed"),
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := New(mockWiFi{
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
