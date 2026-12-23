package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	mywifi "github.com/dmitrys6/task-6/internal/wifi"
)

//go:generate mockery --name=WiFiHandle --testonly --quiet --outpkg=wifi_test --output=. --filename=WiFiHandle_test.go

const (
	macAddrFirst  = "00:11:22:33:44:55"
	macAddrSecond = "aa:bb:cc:dd:ee:ff"
)

var errInterfacesFailed = errors.New("failed to get interfaces")

func helperParseMAC(t *testing.T, raw string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(raw)
	require.NoError(t, err)

	return addr
}

func helperParseMACs(t *testing.T, rawList []string) []net.HardwareAddr {
	t.Helper()

	addrs := make([]net.HardwareAddr, 0, len(rawList))
	for _, raw := range rawList {
		addrs = append(addrs, helperParseMAC(t, raw))
	}

	return addrs
}

func helperMakeInterfaces(t *testing.T) []*wifi.Interface {
	t.Helper()

	return []*wifi.Interface{
		{
			Index:        1,
			Name:         "wlan0",
			HardwareAddr: helperParseMAC(t, macAddrFirst),
			PHY:          0,
			Device:       1,
			Type:         wifi.InterfaceTypeStation,
			Frequency:    2412,
		},
		{
			Index:        2,
			Name:         "wlan1",
			HardwareAddr: helperParseMAC(t, macAddrSecond),
			PHY:          1,
			Device:       2,
			Type:         wifi.InterfaceTypeAP,
			Frequency:    5180,
		},
	}
}

type wifiAddressesTestCase struct {
	name         string
	mockOnFunc   func(t *testing.T, mockWiFi *WiFiHandle)
	expectedMACs []string
	expectedErr  error
}

type wifiNamesTestCase struct {
	name        string
	mockOnFunc  func(t *testing.T, mockWiFi *WiFiHandle)
	expected    []string
	expectedErr error
}

func casesGetAddresses() []wifiAddressesTestCase {
	return []wifiAddressesTestCase{
		{
			name: "success with multiple interfaces",
			mockOnFunc: func(t *testing.T, mockWiFi *WiFiHandle) {
				t.Helper()

				mockWiFi.On("Interfaces").Return(helperMakeInterfaces(t), nil).Once()
			},
			expectedMACs: []string{macAddrFirst, macAddrSecond},
			expectedErr:  nil,
		},
		{
			name: "success with empty interfaces",
			mockOnFunc: func(t *testing.T, mockWiFi *WiFiHandle) {
				t.Helper()

				mockWiFi.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()
			},
			expectedMACs: []string{},
			expectedErr:  nil,
		},
		{
			name: "interfaces error",
			mockOnFunc: func(t *testing.T, mockWiFi *WiFiHandle) {
				t.Helper()

				mockWiFi.On("Interfaces").Return(nil, errInterfacesFailed).Once()
			},
			expectedMACs: nil,
			expectedErr:  errInterfacesFailed,
		},
	}
}

func casesGetNames() []wifiNamesTestCase {
	return []wifiNamesTestCase{
		{
			name: "success with multiple interfaces",
			mockOnFunc: func(t *testing.T, mockWiFi *WiFiHandle) {
				t.Helper()

				mockWiFi.On("Interfaces").Return(helperMakeInterfaces(t), nil).Once()
			},
			expected:    []string{"wlan0", "wlan1"},
			expectedErr: nil,
		},
		{
			name: "success with empty interfaces",
			mockOnFunc: func(t *testing.T, mockWiFi *WiFiHandle) {
				t.Helper()

				mockWiFi.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()
			},
			expected:    []string{},
			expectedErr: nil,
		},
		{
			name: "interfaces error",
			mockOnFunc: func(t *testing.T, mockWiFi *WiFiHandle) {
				t.Helper()

				mockWiFi.On("Interfaces").Return(nil, errInterfacesFailed).Once()
			},
			expected:    nil,
			expectedErr: errInterfacesFailed,
		},
	}
}

func TestWiFiServiceGetAddresses(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetAddresses() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			testCase.mockOnFunc(t, mockWiFi)

			service := mywifi.New(mockWiFi)

			addrs, err := service.GetAddresses()
			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.Nil(t, addrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, helperParseMACs(t, testCase.expectedMACs), addrs)
		})
	}
}

func TestWiFiServiceGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetNames() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			testCase.mockOnFunc(t, mockWiFi)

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
