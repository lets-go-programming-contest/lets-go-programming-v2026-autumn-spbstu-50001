package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	mywifi "github.com/dmitrys6/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfacesFailed = errors.New("failed to get interfaces")

func mustParseMAC(t *testing.T, raw string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(raw)
	require.NoError(t, err)

	return addr
}

func TestWiFiServiceGetAddresses(t *testing.T) {
	t.Parallel()

	macFirst := mustParseMAC(t, "00:11:22:33:44:55")
	macSecond := mustParseMAC(t, "aa:bb:cc:dd:ee:ff")

	testCases := []struct {
		name        string
		interfaces  []*wifi.Interface
		mockErr     error
		expected    []net.HardwareAddr
		expectedErr error
	}{
		{
			name: "success with multiple interfaces",
			interfaces: []*wifi.Interface{
				{
					Index:        1,
					Name:         "wlan0",
					HardwareAddr: macFirst,
					PHY:          0,
					Device:       1,
					Type:         wifi.InterfaceTypeStation,
					Frequency:    2412,
				},
				{
					Index:        2,
					Name:         "wlan1",
					HardwareAddr: macSecond,
					PHY:          1,
					Device:       2,
					Type:         wifi.InterfaceTypeAP,
					Frequency:    5180,
				},
			},
			mockErr:     nil,
			expected:    []net.HardwareAddr{macFirst, macSecond},
			expectedErr: nil,
		},
		{
			name:        "success with empty interfaces",
			interfaces:  []*wifi.Interface{},
			mockErr:     nil,
			expected:    []net.HardwareAddr{},
			expectedErr: nil,
		},
		{
			name:        "interfaces error",
			interfaces:  nil,
			mockErr:     errInterfacesFailed,
			expected:    nil,
			expectedErr: errInterfacesFailed,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(testCase.interfaces, testCase.mockErr).Once()

			service := mywifi.New(mockWiFi)

			addrs, err := service.GetAddresses()
			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, addrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expected, addrs)
		})
	}
}

func TestWiFiServiceGetNames(t *testing.T) {
	t.Parallel()

	macFirst := mustParseMAC(t, "00:11:22:33:44:55")
	macSecond := mustParseMAC(t, "aa:bb:cc:dd:ee:ff")

	testCases := []struct {
		name        string
		interfaces  []*wifi.Interface
		mockErr     error
		expected    []string
		expectedErr error
	}{
		{
			name: "success with multiple interfaces",
			interfaces: []*wifi.Interface{
				{
					Index:        1,
					Name:         "wlan0",
					HardwareAddr: macFirst,
					PHY:          0,
					Device:       1,
					Type:         wifi.InterfaceTypeStation,
					Frequency:    2412,
				},
				{
					Index:        2,
					Name:         "wlan1",
					HardwareAddr: macSecond,
					PHY:          1,
					Device:       2,
					Type:         wifi.InterfaceTypeAP,
					Frequency:    5180,
				},
			},
			mockErr:     nil,
			expected:    []string{"wlan0", "wlan1"},
			expectedErr: nil,
		},
		{
			name:        "success with empty interfaces",
			interfaces:  []*wifi.Interface{},
			mockErr:     nil,
			expected:    []string{},
			expectedErr: nil,
		},
		{
			name:        "interfaces error",
			interfaces:  nil,
			mockErr:     errInterfacesFailed,
			expected:    nil,
			expectedErr: errInterfacesFailed,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(testCase.interfaces, testCase.mockErr).Once()

			service := mywifi.New(mockWiFi)

			names, err := service.GetNames()
			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expected, names)
		})
	}
}
