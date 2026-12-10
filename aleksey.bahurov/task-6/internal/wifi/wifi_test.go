package wifi_test

import (
	"errors"
	"net"
	"strconv"
	"testing"

	myWifi "github.com/Alehandro-de-bah/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfaces = errors.New("interfaces failed")

type testCaseAddrs struct {
	name        string
	addrs       []string
	errExpected error
}

type testCaseNames struct {
	name        string
	names       []string
	errExpected error
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	testCases := []testCaseAddrs{
		{
			name:  "success",
			addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
		},
		{
			name: "empty interfaces",
		},
		{
			name:        "interfaces error",
			errExpected: errInterfaces,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			if tc.errExpected != nil {
				mockWifi.On("Interfaces").Return(nil, tc.errExpected).Once()
			} else {
				ifaces := mockIfacesByAddrs(t, tc.addrs)
				mockWifi.On("Interfaces").Return(ifaces, nil).Once()
			}

			actualAddrs, err := wifiService.GetAddresses()

			if tc.errExpected != nil {
				require.ErrorIs(t, err, tc.errExpected)
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)

			if len(tc.addrs) == 0 {
				require.NotNil(t, actualAddrs)
				require.Empty(t, actualAddrs)

				return
			}

			require.Equal(t, parseMACs(t, tc.addrs), actualAddrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []testCaseNames{
		{
			name:  "success",
			names: []string{"eth0", "wlan0"},
		},
		{
			name: "empty interfaces",
		},
		{
			name:        "interfaces error",
			errExpected: errInterfaces,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			if tc.errExpected != nil {
				mockWifi.On("Interfaces").Return(nil, tc.errExpected).Once()
			} else {
				ifaces := mockIfacesByNames(tc.names)
				mockWifi.On("Interfaces").Return(ifaces, nil).Once()
			}

			actualNames, err := wifiService.GetNames()

			if tc.errExpected != nil {
				require.ErrorIs(t, err, tc.errExpected)
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)

			if len(tc.names) == 0 {
				require.NotNil(t, actualNames)
				require.Empty(t, actualNames)

				return
			}

			require.Equal(t, tc.names, actualNames)
		})
	}
}

func mockIfacesByAddrs(t *testing.T, addrs []string) []*wifi.Interface {
	t.Helper()

	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		interfaces = append(interfaces, &wifi.Interface{
			Name:         "eth" + strconv.Itoa(i),
			HardwareAddr: parseMAC(t, addrStr),
		})
	}

	return interfaces
}

func mockIfacesByNames(names []string) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(names))

	for _, name := range names {
		interfaces = append(interfaces, &wifi.Interface{
			Name: name,
		})
	}

	return interfaces
}

func parseMACs(t *testing.T, macStrs []string) []net.HardwareAddr {
	t.Helper()

	addrs := make([]net.HardwareAddr, 0, len(macStrs))
	for _, addr := range macStrs {
		addrs = append(addrs, parseMAC(t, addr))
	}

	return addrs
}

func parseMAC(t *testing.T, macStr string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(macStr)
	require.NoError(t, err)

	return hwAddr
}
