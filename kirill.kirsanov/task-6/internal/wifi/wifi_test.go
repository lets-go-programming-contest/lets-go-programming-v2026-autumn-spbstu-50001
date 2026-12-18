package wifi_test

import (
	"errors"
	"net"
	"testing"

	taskwifi "github.com/kirillkirsanov2007/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfaces = errors.New("interfaces error")

func TestNew(t *testing.T) {
	t.Parallel()

	mockWiFi := taskwifi.NewMockWiFiHandle(t)

	service := taskwifi.New(mockWiFi)

	require.NotNil(t, service.WiFi)
}

func TestGetAddressesSuccess(t *testing.T) {
	t.Parallel()

	mockWiFi := taskwifi.NewMockWiFiHandle(t)

	address1, err := net.ParseMAC("00:11:22:33:44:55")
	require.NoError(t, err)

	address2, err := net.ParseMAC("AA:BB:CC:DD:EE:FF")
	require.NoError(t, err)

	mockWiFi.On("Interfaces").Return([]*mdwifi.Interface{
		{Name: "wlan0", HardwareAddr: address1},
		{Name: "wlan1", HardwareAddr: address2},
	}, nil)

	service := taskwifi.New(mockWiFi)

	addresses, err := service.GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{address1, address2}, addresses)
	mockWiFi.AssertExpectations(t)
}

func TestGetAddressesError(t *testing.T) {
	t.Parallel()

	mockWiFi := taskwifi.NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return(
		([]*mdwifi.Interface)(nil),
		errInterfaces,
	)

	service := taskwifi.New(mockWiFi)

	addresses, err := service.GetAddresses()

	require.Error(t, err)
	require.Nil(t, addresses)
	require.ErrorContains(t, err, "getting interfaces")
	mockWiFi.AssertExpectations(t)
}

func TestGetAddressesEmpty(t *testing.T) {
	t.Parallel()

	mockWiFi := taskwifi.NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return([]*mdwifi.Interface{}, nil)

	service := taskwifi.New(mockWiFi)

	addresses, err := service.GetAddresses()

	require.NoError(t, err)
	require.Empty(t, addresses)
	mockWiFi.AssertExpectations(t)
}

func TestGetNamesSuccess(t *testing.T) {
	t.Parallel()

	mockWiFi := taskwifi.NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return([]*mdwifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}, nil)

	service := taskwifi.New(mockWiFi)

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)
	mockWiFi.AssertExpectations(t)
}

func TestGetNamesError(t *testing.T) {
	t.Parallel()

	mockWiFi := taskwifi.NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return(
		([]*mdwifi.Interface)(nil),
		errInterfaces,
	)

	service := taskwifi.New(mockWiFi)

	names, err := service.GetNames()

	require.Error(t, err)
	require.Nil(t, names)
	require.ErrorContains(t, err, "getting interfaces")
	mockWiFi.AssertExpectations(t)
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	mockWiFi := taskwifi.NewMockWiFiHandle(t)

	mockWiFi.On("Interfaces").Return([]*mdwifi.Interface{}, nil)

	service := taskwifi.New(mockWiFi)

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
	mockWiFi.AssertExpectations(t)
}
