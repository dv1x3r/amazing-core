package gsf

import "strings"

type Platform uint8

const (
	PlatformUnknown Platform = iota
	PlatformWindows
	PlatformOSX
	PlatformUnity3
)

func (p Platform) String() string {
	switch p {
	case PlatformWindows:
		return "windows"
	case PlatformOSX:
		return "osx"
	case PlatformUnity3:
		return "unity3"
	default:
		return "unknown"
	}
}

func ParsePlatform(machineOS, unityVersion string) Platform {
	s := strings.ToLower(machineOS)
	switch {
	case strings.HasPrefix(unityVersion, "3."):
		return PlatformUnity3
	case strings.HasPrefix(s, "windows"):
		return PlatformWindows
	case strings.HasPrefix(s, "mac os x"):
		return PlatformOSX
	default:
		return PlatformUnknown
	}
}
