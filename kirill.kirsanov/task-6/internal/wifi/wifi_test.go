package wifi

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	mockWiFi := NewMockWiFiHandle(t)

	service := New(mockWiFi)

	require.NotNil(t, service.WiFi)
}

func TestGetAddressesSuccess(t *testing.T) {
	mockWiFi := NewMockWiFiHandle(t)

	address1, err := net.ParseMAC("00:11:22:33:44:55")
	require.NoError(t, err)

	address2, err := net.ParseMAC("AA:BB:CC:DD:EE:FF")
	require.NoError(t, err)

	mockWiFi.On("Interfaces").Return([]*wifi.Interface{
		{Name: "wlan0", HardwareAddr: address1},
		{Name: "wlan1", HardwareAddr: address2},
	}, nil)

	service := New(mockWiFi)

	addresses, err := service.GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{address1, address2}, addresses)
	mockWiFi.AssertExpectations(t)
}

func TestGetAddressesError(t *testing.T) {
	mockWiFi := NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return(
		([]*wifi.Interface)(nil),
		errors.New("interfaces error"),
	)

	service := New(mockWiFi)

	addresses, err := service.GetAddresses()

	require.Error(t, err)
	require.Nil(t, addresses)
	require.ErrorContains(t, err, "getting interfaces")
	mockWiFi.AssertExpectations(t)
}

func TestGetAddressesEmpty(t *testing.T) {
	mockWiFi := NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return([]*wifi.Interface{}, nil)

	service := New(mockWiFi)

	addresses, err := service.GetAddresses()

	require.NoError(t, err)
	require.Empty(t, addresses)
	mockWiFi.AssertExpectations(t)
}

func TestGetNamesSuccess(t *testing.T) {
	mockWiFi := NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return([]*wifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}, nil)

	service := New(mockWiFi)

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)
	mockWiFi.AssertExpectations(t)
}

func TestGetNamesError(t *testing.T) {
	mockWiFi := NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return(
		([]*wifi.Interface)(nil),
		errors.New("interfaces error"),
	)

	service := New(mockWiFi)

	names, err := service.GetNames()

	require.Error(t, err)
	require.Nil(t, names)
	require.ErrorContains(t, err, "getting interfaces")
	mockWiFi.AssertExpectations(t)
}

func TestGetNamesEmpty(t *testing.T) {
	mockWiFi := NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return([]*wifi.Interface{}, nil)

	service := New(mockWiFi)

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
	mockWiFi.AssertExpectations(t)
}
