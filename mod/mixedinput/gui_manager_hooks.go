package mixedinput

// bool CR4GuiManager::OpenRootMenu(this, CName *name, initData).
func (m *MixedInput) openRootMenu(guiManager, name, initData uintptr) uintptr {
	m.guiManager.Store(guiManager)

	return m.openRootMenuDetour.CallOriginal(guiManager, name, initData)
}
