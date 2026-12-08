package mixedinput

import "unsafe"

// In gamepad mode a mouse key leaves the last used device the announced one. inputModeFromKey then reads
// CName touchscreen, which skips every input mode store and OnInputDeviceChanged.
func (m *MixedInput) inputModeFromKey(listener, events, arg3, arg4 uintptr) uintptr {
	deviceManager := m.deviceManager.Load()
	if deviceManager != 0 && m.shouldMixInput() &&
		*(*uint32)(unsafe.Pointer(listener + m.inputModeOffset)) == inputModeGamepad &&
		*(*uint32)(unsafe.Pointer(deviceManager + m.lastUsedDeviceNameOffset)) ==
			*(*uint32)(unsafe.Pointer(listener + m.announcedDeviceNameOffset)) {
		m.shouldKeepInputMode.Store(true)
		defer m.shouldKeepInputMode.Store(false)
	}

	return m.inputModeFromKeyDetour.CallOriginal(listener, events, arg3, arg4)
}
