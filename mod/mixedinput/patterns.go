package mixedinput

import "github.com/Alia5/Witcher3RemasteredMixedInput/pattern"

const (
	inputDeviceManagerTypeName = ".?AVCInputDeviceManagerWin32@@"
	mouseRawInputTypeName      = ".?AVCInputDeviceMouseRawInput@@"
	mouseDInputTypeName        = ".?AVCInputDeviceMouseDInput@@"
)

// inputModeFromKey is CInputManager IRawInputListener slot 0. Per buffered key r15d is the EInputKey,
// r10d the input mode it selects: 0 gamepad, 1 keyboard, 2 mouse, 3 unknown. Mouse folds into keyboard
// after the loop. Anchor, unique in the image:
//
//	41 8D 87 1C FF FF FF  lea   eax, [r15-IK_MouseX]
//	83 F8 03              cmp   eax, IK_MouseW-IK_MouseX

var MouseAxisKeysPattern = pattern.MustParse("8D 87 1C FF FF FF 83 F8 03")

// Mouse key case in inputModeFromKey, one each for IK_LeftMouse..IK_MiddleMouse, IK_Mouse4..IK_Mouse8
// and IK_MouseX..IK_MouseW.
//
//	41 BA 02 00 00 00     mov   r10d, mouse
//	EB rel8               jmp   set input mode
//
// set input mode:
//
//	8B 05 rel32           mov   eax, CName touchscreen
//	39 45 disp8           cmp   last used device name, eax
//	74 rel8               jz    keep input mode
//	45 89 95 disp32       mov   [r13+input mode], r10d
//
// keep input mode:

var MouseInputModePattern = pattern.MustParse("41 BA 02 00 00 00 EB")

// Unknown key case in inputModeFromKey.
//
//	41 BA 03 00 00 00     mov   r10d, unknown
//	EB rel8               jmp   keep input mode

var UnknownInputModePattern = pattern.MustParse("41 BA 03 00 00 00 EB")

// End of inputModeFromKey: the announced device name is stored before OnInputDeviceChanged.
//
//	49 8B CE              mov   rcx, r14
//	41 89 85 disp32       mov   [r13+announced device name], eax
//	E8 rel32              call

var AnnouncedDeviceNameStorePattern = pattern.MustParse("49 8B CE 41 89 85 ?? ?? ?? ?? E8")

// CInputDeviceManagerWin32 Update, IInputDeviceManager slot 3: a device that appended events names
// the last used device. The name picks the gamepad prompts and fires OnInputDeviceChanged.
//
//	FF 50 disp8           call  [rax+GetName]
//	41 B4 01              mov   r12b, 1
//	8B 08                 mov   ecx, [rax]
//	89 8F disp32          mov   [rdi+last used device name], ecx

var DeviceNameStorePattern = pattern.MustParse("FF 50 ?? 41 B4 01 8B 08 89 8F")

// bool CR4GuiManager::OpenRootMenu(this, CName *name, initData), method table slot 85: replaces the root
// menu, which IsAnyMenu tests for null. Anchor, unique in the image:
//
//	49 8B D8              mov   rbx, r8
//	48 8B 89 disp32       mov   rcx, [rcx+root menu]
//	48 8B FA              mov   rdi, rdx
//	48 85 C9              test  rcx, rcx

var OpenRootMenuPattern = pattern.MustParse("49 8B D8 48 8B 89 ?? ?? ?? ?? 48 8B FA 48 85 C9")
