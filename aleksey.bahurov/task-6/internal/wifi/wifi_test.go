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

//go:generate mockery --name WiFiHandle --testonly --quiet --outpkg wifi_test --output .

var errInterfaces = errors.New("interfaces failed")

type testCaseWifi struct {
	name        string
	mockOnFunc  func(t *testing.T, mockWifi *WiFiHandle)
	want        []string
	errExpected error
	errContains string
}

func caseEmptyInterfaces() testCaseWifi {
	return testCaseWifi{
		name: "empty interfaces",
		mockOnFunc: func(_ *testing.T, mockWifi *WiFiHandle) {
			mockWifi.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()
		},
		want:        nil,
		errExpected: nil,
		errContains: "",
	}
}

func caseInterfacesError() testCaseWifi {
	return testCaseWifi{
		name: "interfaces error",
		mockOnFunc: func(_ *testing.T, mockWifi *WiFiHandle) {
			mockWifi.On("Interfaces").Return(nil, errInterfaces).Once()
		},
		want:        nil,
		errExpected: errInterfaces,
		errContains: "getting interfaces",
	}
}

func casesGetAddresses() []testCaseWifi {
	return []testCaseWifi{
		{
			name: "success",
			mockOnFunc: func(t *testing.T, mockWifi *WiFiHandle) {
				t.Helper()

				ifaces := helperIfacesByAddrs(t, []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"})
				mockWifi.On("Interfaces").Return(ifaces, nil).Once()
			},
			want:        []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
			errExpected: nil,
			errContains: "",
		},
		caseEmptyInterfaces(),
		caseInterfacesError(),
	}
}

func casesGetNames() []testCaseWifi {
	return []testCaseWifi{
		{
			name: "success",
			mockOnFunc: func(t *testing.T, mockWifi *WiFiHandle) {
				t.Helper()

				ifaces := helperIfacesByNames(t, []string{"eth0", "wlan0"})
				mockWifi.On("Interfaces").Return(ifaces, nil).Once()
			},
			want:        []string{"eth0", "wlan0"},
			errExpected: nil,
			errContains: "",
		},
		caseEmptyInterfaces(),
		caseInterfacesError(),
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, tc := range casesGetAddresses() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			tc.mockOnFunc(t, mockWifi)

			wifiService := myWifi.New(mockWifi)

			actualAddrs, err := wifiService.GetAddresses()

			if tc.errContains != "" {
				require.ErrorContains(t, err, tc.errContains)

				if tc.errExpected != nil {
					require.ErrorIs(t, err, tc.errExpected)
				}

				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)

			if len(tc.want) == 0 {
				require.Empty(t, actualAddrs)

				return
			}

			require.Equal(t, helperParseMACs(t, tc.want), actualAddrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, tc := range casesGetNames() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			tc.mockOnFunc(t, mockWifi)

			wifiService := myWifi.New(mockWifi)

			actualNames, err := wifiService.GetNames()

			if tc.errContains != "" {
				require.ErrorContains(t, err, tc.errContains)

				if tc.errExpected != nil {
					require.ErrorIs(t, err, tc.errExpected)
				}

				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)

			if len(tc.want) == 0 {
				require.Empty(t, actualNames)

				return
			}

			require.Equal(t, tc.want, actualNames)
		})
	}
}

func helperIfacesByAddrs(t *testing.T, addrs []string) []*wifi.Interface {
	t.Helper()

	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		interfaces = append(interfaces, &wifi.Interface{
			Name:         "eth" + strconv.Itoa(i),
			HardwareAddr: helperParseMAC(t, addrStr),
		})
	}

	return interfaces
}

func helperIfacesByNames(t *testing.T, names []string) []*wifi.Interface {
	t.Helper()

	interfaces := make([]*wifi.Interface, 0, len(names))

	for _, name := range names {
		interfaces = append(interfaces, &wifi.Interface{
			Name: name,
		})
	}

	return interfaces
}

func helperParseMACs(t *testing.T, macStrs []string) []net.HardwareAddr {
	t.Helper()

	addrs := make([]net.HardwareAddr, 0, len(macStrs))
	for _, addr := range macStrs {
		addrs = append(addrs, helperParseMAC(t, addr))
	}

	return addrs
}

func helperParseMAC(t *testing.T, macStr string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(macStr)
	require.NoError(t, err)

	return hwAddr
}
