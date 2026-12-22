package wifi_test

import (
	"errors"
	"net"
	"testing"

	myWifi "github.com/yarsoleg/task-6/internal/wifi"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errWiFi = errors.New("wifi error")

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		mockWiFi := NewWiFiHandle(t)
		service := myWifi.New(mockWiFi)

		mac1, _ := net.ParseMAC("00:11:22:33:44:55")
		mac2, _ := net.ParseMAC("aa:bb:cc:dd:ee:ff")

		mockWiFi.On("Interfaces").Return([]*wifi.Interface{
			{HardwareAddr: mac1},
			{HardwareAddr: mac2},
		}, nil).Once()

		addrs, err := service.GetAddresses()
		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{mac1, mac2}, addrs)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()
		mockWiFi := NewWiFiHandle(t)
		service := myWifi.New(mockWiFi)

		mockWiFi.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()

		addrs, err := service.GetAddresses()
		require.NoError(t, err)
		require.NotNil(t, addrs)
		require.Empty(t, addrs)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()
		mockWiFi := NewWiFiHandle(t)
		service := myWifi.New(mockWiFi)

		mockWiFi.On("Interfaces").Return(nil, errWiFi).Once()

		addrs, err := service.GetAddresses()
		require.ErrorIs(t, err, errWiFi)
		require.Nil(t, addrs)
	})
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		mockWiFi := NewWiFiHandle(t)
		service := myWifi.New(mockWiFi)

		mockWiFi.On("Interfaces").Return([]*wifi.Interface{
			{Name: "eth0"},
			{Name: "wlan0"},
		}, nil).Once()

		names, err := service.GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{"eth0", "wlan0"}, names)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()
		mockWiFi := NewWiFiHandle(t)
		service := myWifi.New(mockWiFi)

		mockWiFi.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()

		names, err := service.GetNames()
		require.NoError(t, err)
		require.NotNil(t, names)
		require.Empty(t, names)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()
		mockWiFi := NewWiFiHandle(t)
		service := myWifi.New(mockWiFi)

		mockWiFi.On("Interfaces").Return(nil, errWiFi).Once()

		names, err := service.GetNames()
		require.ErrorIs(t, err, errWiFi)
		require.Nil(t, names)
	})
}
