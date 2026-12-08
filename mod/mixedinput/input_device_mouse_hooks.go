package mixedinput

import (
	"unsafe"

	"github.com/Alia5/Witcher3RemasteredMixedInput/hook"
)

// A mouse device names the last used device, so mouse events keep it.
func (m *MixedInput) mouseDeviceName(patch *hook.TablePatch) func(device, name uintptr) uintptr {
	return func(device, name uintptr) uintptr {
		deviceManager := m.deviceManager.Load()
		if deviceManager == 0 || !m.shouldMixInput() {
			return patch.CallOriginal(device, name)
		}

		*(*uint32)(unsafe.Pointer(name)) = *(*uint32)(unsafe.Pointer(deviceManager + m.lastUsedDeviceNameOffset))

		return name
	}
}
