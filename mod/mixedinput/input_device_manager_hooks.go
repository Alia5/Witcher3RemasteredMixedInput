package mixedinput

import "unsafe"

// CName *CInputDeviceManagerWin32::GetLastUsedDeviceName(this, CName *name).
func (m *MixedInput) lastUsedDeviceName(deviceManager, name uintptr) uintptr {
	if !m.shouldKeepInputMode.Load() {
		return m.lastUsedDeviceNamePatch.CallOriginal(deviceManager, name)
	}

	*(*uint32)(unsafe.Pointer(name)) = *(*uint32)(unsafe.Pointer(m.touchscreenName))

	return name
}

// The input device manager calls the devices' GetName from Update only.
func (m *MixedInput) update(deviceManager, events uintptr) uintptr {
	m.deviceManager.Store(deviceManager)

	return m.deviceManagerUpdatePatch.CallOriginal(deviceManager, events)
}
