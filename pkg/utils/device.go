package utils

import (
	"github.com/avct/uasurfer"
)

func GetPlatform(userAgent string) string {
	ua := uasurfer.Parse(userAgent)

	switch ua.OS.Platform {
	case uasurfer.PlatformWindows:
		return "Windows"
	case uasurfer.PlatformMac:
		return "macOS"
	case uasurfer.PlatformLinux:
		return "Linux"
	case uasurfer.PlatformiPhone:
		return "iOS"
	case uasurfer.PlatformiPad:
		return "iPadOS"
	case uasurfer.PlatformBlackberry:
		return "Blackberry"
	case uasurfer.PlatformWindowsPhone:
		return "Windows Phone"
	case uasurfer.PlatformPlaystation:
		return "PlayStation"
	case uasurfer.PlatformXbox:
		return "Xbox"
	case uasurfer.PlatformNintendo:
		return "Nintendo"
	case uasurfer.PlatformBot:
		return "Bot"
	default:
		return "Unknown"
	}
}

func GetOperatingSystem(userAgent string) string {
	ua := uasurfer.Parse(userAgent)

	switch ua.OS.Name {
	case uasurfer.OSWindows:
		return "Windows"
	case uasurfer.OSMacOSX:
		return "macOS"
	case uasurfer.OSLinux:
		return "Linux"
	case uasurfer.OSiOS:
		return "iOS"
	case uasurfer.OSAndroid:
		return "Android"
	case uasurfer.OSChromeOS:
		return "Chrome OS"
	case uasurfer.OSBlackberry:
		return "Blackberry"
	case uasurfer.OSWindowsPhone:
		return "Windows Phone"
	default:
		return "Unknown"
	}
}

func GetDeviceType(userAgent string) string {
	ua := uasurfer.Parse(userAgent)
	switch ua.DeviceType {
	case uasurfer.DeviceComputer:
		return "desktop"
	case uasurfer.DeviceTablet:
		return "tablet"
	case uasurfer.DevicePhone:
		return "mobile"
	case uasurfer.DeviceConsole:
		return "console"
	case uasurfer.DeviceWearable:
		return "wearable"
	default:
		return "unknown"
	}

}

func IsDesktopDevice(userAgent string) bool {
	return GetDeviceType(userAgent) == "desktop"
}

func IsMobileDevice(userAgent string) bool {
	ua := uasurfer.Parse(userAgent)

	if ua.DeviceType == uasurfer.DevicePhone || ua.DeviceType == uasurfer.DeviceTablet {
		return true
	}
	return false
}
