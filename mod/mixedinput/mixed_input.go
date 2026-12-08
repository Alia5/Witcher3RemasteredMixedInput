package mixedinput

import (
	"errors"
	"fmt"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/arch/x86/x86asm"

	"github.com/Alia5/Witcher3RemasteredMixedInput/game"
	"github.com/Alia5/Witcher3RemasteredMixedInput/hook"
	"github.com/Alia5/Witcher3RemasteredMixedInput/log"
	"github.com/Alia5/Witcher3RemasteredMixedInput/pattern"
)

const name = "mixed_input"

const longMode = 64

const inputModeGamepad = 0

var (
	ErrUnknownKeyCaseNotFound             = errors.New("inputModeFromKey has no single unknown key case")
	ErrMouseKeyCaseNotFound               = errors.New("inputModeFromKey has no mouse key case")
	ErrMouseKeyCaseDisagrees              = errors.New("inputModeFromKey mouse key cases do not share the input mode store")
	ErrKeepInputModeDisagrees             = errors.New("inputModeFromKey unknown key case does not lead past the input mode store")
	ErrTouchscreenNameNotFound            = errors.New("inputModeFromKey input mode store does not start with CName touchscreen")
	ErrAnnouncedDeviceNameStoreNotFound   = errors.New("inputModeFromKey has no single announced device name store")
	ErrDeviceNameStoreDisagrees           = errors.New("device name store does not call GetName through the method table")
	ErrUpdateOutsideDeviceTable           = errors.New("device name store is not in the input device manager method table")
	ErrLastUsedDeviceNameSlotOutsideTable = errors.New("GetLastUsedDeviceName slot is outside the input device manager method table")
	ErrGetNameSlotOutsideTable            = errors.New("GetName slot is outside the mouse device method table")
	ErrRootMenuLoadDisagrees              = errors.New("OpenRootMenu does not load the root menu")
)

// MixedInput leaves the input mode and the last used device unchanged on mouse input outside menus.
type MixedInput struct {
	log        *log.TraceLogger
	installErr error

	openRootMenuDetour       hook.Detour
	inputModeFromKeyDetour   hook.Detour
	lastUsedDeviceNamePatch  hook.TablePatch
	deviceManagerUpdatePatch hook.TablePatch
	mouseRawInputNamePatch   hook.TablePatch
	mouseDInputNamePatch     hook.TablePatch

	guiManager                atomic.Uintptr
	deviceManager             atomic.Uintptr
	shouldKeepInputMode       atomic.Bool
	rootMenuOffset            uintptr
	lastUsedDeviceNameOffset  uintptr
	inputModeOffset           uintptr
	announcedDeviceNameOffset uintptr
	touchscreenName           uintptr
}

func New() *MixedInput {
	return &MixedInput{
		log: log.TraceLoggerWith("mod", name),
	}
}

func (*MixedInput) Name() string {
	return name
}

func (m *MixedInput) Install() error {
	m.installErr = m.install()

	return m.installErr
}

func (m *MixedInput) Installed() (bool, error) {
	return m.openRootMenuDetour.Installed() &&
		m.inputModeFromKeyDetour.Installed() &&
		m.lastUsedDeviceNamePatch.Installed() &&
		m.deviceManagerUpdatePatch.Installed() &&
		m.mouseRawInputNamePatch.Installed() &&
		m.mouseDInputNamePatch.Installed(), m.installErr
}

func (m *MixedInput) Remove() error {
	return errors.Join(
		m.mouseDInputNamePatch.Restore(),
		m.mouseRawInputNamePatch.Restore(),
		m.deviceManagerUpdatePatch.Restore(),
		m.inputModeFromKeyDetour.Restore(),
		m.lastUsedDeviceNamePatch.Restore(),
		m.openRootMenuDetour.Restore(),
	)
}

func (m *MixedInput) install() error {
	module, image, err := game.Module()
	if err != nil {
		return err
	}

	mouseAxisKeys, err := hook.FindUniquePattern(module, image, MouseAxisKeysPattern)
	if err != nil {
		return fmt.Errorf("inputModeFromKey: %w", err)
	}

	inputModeFromKey, err := hook.FunctionStart(module, image, mouseAxisKeys)
	if err != nil {
		return fmt.Errorf("inputModeFromKey: %w", err)
	}

	touchscreenName, inputModeOffset, err := inputModeStore(module, image, inputModeFromKey)
	if err != nil {
		return err
	}

	announcedDeviceNameOffset, err := announcedDeviceNameDisplacement(module, image, inputModeFromKey)
	if err != nil {
		return err
	}

	getLastUsedDeviceNameOffset, err := getLastUsedDeviceNameDisplacement(module, image, inputModeFromKey)
	if err != nil {
		return err
	}

	deviceNameStore, err := hook.FindUniquePattern(module, image, DeviceNameStorePattern)
	if err != nil {
		return fmt.Errorf("device name store: %w", err)
	}

	getNameSlotOffset, lastUsedDeviceNameOffset, err := deviceNameDisplacements(module, image, deviceNameStore)
	if err != nil {
		return err
	}

	update, err := hook.FunctionStart(module, image, deviceNameStore)
	if err != nil {
		return fmt.Errorf("device name store: %w", err)
	}

	deviceManagerTable, err := hook.MethodTable(module, inputDeviceManagerTypeName)
	if err != nil {
		return err
	}

	updateSlot, _, err := hook.SlotOf(module, image, deviceManagerTable, update)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUpdateOutsideDeviceTable, err)
	}

	deviceManagerEntries := hook.MethodTableEntries(module, image, deviceManagerTable)

	getLastUsedDeviceNameIndex := int(getLastUsedDeviceNameOffset / unsafe.Sizeof(uintptr(0)))
	if getLastUsedDeviceNameIndex >= len(deviceManagerEntries) {
		return fmt.Errorf("%w: slot %d of %d", ErrLastUsedDeviceNameSlotOutsideTable,
			getLastUsedDeviceNameIndex, len(deviceManagerEntries))
	}

	rootMenuLoad, err := hook.FindUniquePattern(module, image, OpenRootMenuPattern)
	if err != nil {
		return fmt.Errorf("OpenRootMenu: %w", err)
	}

	openRootMenu, err := hook.FunctionStart(module, image, rootMenuLoad)
	if err != nil {
		return fmt.Errorf("OpenRootMenu: %w", err)
	}

	rootMenuOffset, err := rootMenuDisplacement(module, image, rootMenuLoad)
	if err != nil {
		return err
	}

	m.rootMenuOffset = rootMenuOffset
	m.lastUsedDeviceNameOffset = lastUsedDeviceNameOffset
	m.inputModeOffset = inputModeOffset
	m.announcedDeviceNameOffset = announcedDeviceNameOffset
	m.touchscreenName = touchscreenName

	err = m.lastUsedDeviceNamePatch.Apply(deviceManagerTable+getLastUsedDeviceNameOffset,
		deviceManagerEntries[getLastUsedDeviceNameIndex], syscall.NewCallback(m.lastUsedDeviceName))
	if err != nil {
		return fmt.Errorf("input device manager GetLastUsedDeviceName: %w", err)
	}

	err = m.inputModeFromKeyDetour.Apply(inputModeFromKey, syscall.NewCallback(m.inputModeFromKey))
	if err != nil {
		return errors.Join(fmt.Errorf("inputModeFromKey: %w", err), m.lastUsedDeviceNamePatch.Restore())
	}

	err = m.deviceManagerUpdatePatch.Apply(updateSlot, update, syscall.NewCallback(m.update))
	if err != nil {
		return errors.Join(fmt.Errorf("input device manager Update: %w", err),
			m.inputModeFromKeyDetour.Restore(), m.lastUsedDeviceNamePatch.Restore())
	}

	err = m.patchMouseDeviceName(module, image, mouseRawInputTypeName, getNameSlotOffset, &m.mouseRawInputNamePatch)
	if err != nil {
		return errors.Join(err, m.deviceManagerUpdatePatch.Restore(),
			m.inputModeFromKeyDetour.Restore(), m.lastUsedDeviceNamePatch.Restore())
	}

	err = m.patchMouseDeviceName(module, image, mouseDInputTypeName, getNameSlotOffset, &m.mouseDInputNamePatch)
	if err != nil {
		return errors.Join(err, m.mouseRawInputNamePatch.Restore(), m.deviceManagerUpdatePatch.Restore(),
			m.inputModeFromKeyDetour.Restore(), m.lastUsedDeviceNamePatch.Restore())
	}

	err = m.openRootMenuDetour.Apply(openRootMenu, syscall.NewCallback(m.openRootMenu))
	if err != nil {
		return errors.Join(fmt.Errorf("OpenRootMenu: %w", err), m.mouseDInputNamePatch.Restore(),
			m.mouseRawInputNamePatch.Restore(), m.deviceManagerUpdatePatch.Restore(),
			m.inputModeFromKeyDetour.Restore(), m.lastUsedDeviceNamePatch.Restore())
	}

	m.log.Debug("hooked input mode and last used device",
		"openRootMenu", fmt.Sprintf("%#x", openRootMenu),
		"rootMenuOffset", fmt.Sprintf("%#x", rootMenuOffset),
		"inputModeFromKey", fmt.Sprintf("%#x", inputModeFromKey),
		"touchscreenName", fmt.Sprintf("%#x", touchscreenName),
		"inputModeOffset", fmt.Sprintf("%#x", inputModeOffset),
		"announcedDeviceNameOffset", fmt.Sprintf("%#x", announcedDeviceNameOffset),
		"getLastUsedDeviceNameOffset", fmt.Sprintf("%#x", getLastUsedDeviceNameOffset),
		"update", fmt.Sprintf("%#x", update),
		"updateSlot", fmt.Sprintf("%#x", updateSlot),
		"getNameSlotOffset", fmt.Sprintf("%#x", getNameSlotOffset),
		"lastUsedDeviceNameOffset", fmt.Sprintf("%#x", lastUsedDeviceNameOffset))

	return nil
}

// inputModeStore returns the CName touchscreen address and the input mode displacement of the store all mouse
// key cases jump to.
func inputModeStore(module uintptr, image []byte, inputModeFromKey uintptr) (uintptr, uintptr, error) {
	unknownCases, err := inputModeCases(module, image, inputModeFromKey, UnknownInputModePattern)
	if err != nil {
		return 0, 0, err
	}

	if len(unknownCases) != 1 {
		return 0, 0, fmt.Errorf("%w: %d found", ErrUnknownKeyCaseNotFound, len(unknownCases))
	}

	keepInputMode, err := caseJumpTarget(module, image, unknownCases[0])
	if err != nil {
		return 0, 0, err
	}

	mouseCases, err := inputModeCases(module, image, inputModeFromKey, MouseInputModePattern)
	if err != nil {
		return 0, 0, err
	}

	if len(mouseCases) == 0 {
		return 0, 0, ErrMouseKeyCaseNotFound
	}

	setInputMode, err := caseJumpTarget(module, image, mouseCases[0])
	if err != nil {
		return 0, 0, err
	}

	for _, mouseCase := range mouseCases {
		target, err := caseJumpTarget(module, image, mouseCase)
		if err != nil {
			return 0, 0, err
		}

		if target != setInputMode {
			return 0, 0, fmt.Errorf("%w: %#x leads to %#x, %#x to %#x",
				ErrMouseKeyCaseDisagrees, mouseCase, target, mouseCases[0], setInputMode)
		}
	}

	inputModeOffset, err := inputModeDisplacement(module, image, setInputMode, keepInputMode)
	if err != nil {
		return 0, 0, err
	}

	touchscreenName, _, ok := hook.ReferencedAddressAt(module, image, setInputMode-module)
	if !ok {
		return 0, 0, fmt.Errorf("%w: %#x", ErrTouchscreenNameNotFound, setInputMode)
	}

	return touchscreenName, inputModeOffset, nil
}

// inputModeCases returns the matches of p inside inputModeFromKey.
func inputModeCases(module uintptr, image []byte, inputModeFromKey uintptr, p pattern.Pattern) ([]uintptr, error) {
	cases := []uintptr{}

	for _, hit := range hook.FindPattern(module, image, p) {
		function, err := hook.FunctionStart(module, image, hit)
		if errors.Is(err, hook.ErrFunctionNotFound) {
			continue
		}

		if err != nil {
			return nil, err
		}

		if function == inputModeFromKey {
			cases = append(cases, hit)
		}
	}

	return cases, nil
}

// caseJumpTarget returns where the jmp rel8 closing an inputModeFromKey case leads.
func caseJumpTarget(module uintptr, image []byte, inputModeCase uintptr) (uintptr, error) {
	mov, err := x86asm.Decode(image[inputModeCase-module:], longMode)
	if err != nil {
		return 0, fmt.Errorf("case at %#x: %w", inputModeCase, err)
	}

	target, _, ok := hook.DecodeRelativeJumpAt(module, image, inputModeCase-module+uintptr(mov.Len))
	if !ok {
		return 0, fmt.Errorf("case at %#x: %w", inputModeCase, ErrKeepInputModeDisagrees)
	}

	return target, nil
}

// The last instruction from setInputMode up to keepInputMode stores the input mode.
func inputModeDisplacement(module uintptr, image []byte, setInputMode, keepInputMode uintptr) (uintptr, error) {
	at := setInputMode
	last := x86asm.Inst{}

	for at < keepInputMode {
		inst, err := x86asm.Decode(image[at-module:], longMode)
		if err != nil {
			return 0, fmt.Errorf("input mode store at %#x: %w", at, err)
		}

		last = inst
		at += uintptr(inst.Len)
	}

	inputMode, store := last.Args[0].(x86asm.Mem)
	if at != keepInputMode || last.Op != x86asm.MOV || !store {
		return 0, fmt.Errorf("%w: %#x to %#x", ErrKeepInputModeDisagrees, setInputMode, keepInputMode)
	}

	return uintptr(inputMode.Disp), nil
}

func announcedDeviceNameDisplacement(module uintptr, image []byte, inputModeFromKey uintptr) (uintptr, error) {
	stores, err := inputModeCases(module, image, inputModeFromKey, AnnouncedDeviceNameStorePattern)
	if err != nil {
		return 0, err
	}

	if len(stores) != 1 {
		return 0, fmt.Errorf("%w: %d found", ErrAnnouncedDeviceNameStoreNotFound, len(stores))
	}

	movListener, err := x86asm.Decode(image[stores[0]-module:], longMode)
	if err != nil {
		return 0, fmt.Errorf("announced device name store at %#x: %w", stores[0], err)
	}

	store := stores[0] + uintptr(movListener.Len)

	inst, err := x86asm.Decode(image[store-module:], longMode)
	if err != nil {
		return 0, fmt.Errorf("announced device name store at %#x: %w", store, err)
	}

	announcedDeviceName, ok := inst.Args[0].(x86asm.Mem)
	if !ok {
		return 0, fmt.Errorf("%w: %#x", ErrAnnouncedDeviceNameStoreNotFound, store)
	}

	return uintptr(announcedDeviceName.Disp), nil
}

// inputModeFromKey first calls GetLastUsedDeviceName through the input device manager method table.
func getLastUsedDeviceNameDisplacement(module uintptr, image []byte, inputModeFromKey uintptr) (uintptr, error) {
	for at := inputModeFromKey; ; {
		inst, err := x86asm.Decode(image[at-module:], longMode)
		if err != nil {
			return 0, fmt.Errorf("inputModeFromKey GetLastUsedDeviceName call at %#x: %w", at, err)
		}

		getLastUsedDeviceName, indirect := inst.Args[0].(x86asm.Mem)
		if inst.Op == x86asm.CALL && indirect {
			return uintptr(getLastUsedDeviceName.Disp), nil
		}

		at += uintptr(inst.Len)
	}
}

// deviceNameDisplacements returns the GetName method table offset and the last used device name offset.
func deviceNameDisplacements(module uintptr, image []byte, deviceNameStore uintptr) (uintptr, uintptr, error) {
	at := deviceNameStore - module

	call, err := x86asm.Decode(image[at:], longMode)
	if err != nil {
		return 0, 0, fmt.Errorf("device name store at %#x: %w", deviceNameStore, err)
	}

	getName, ok := call.Args[0].(x86asm.Mem)
	if !ok {
		return 0, 0, fmt.Errorf("%w: %#x", ErrDeviceNameStoreDisagrees, deviceNameStore)
	}

	for at += uintptr(call.Len); ; {
		inst, err := x86asm.Decode(image[at:], longMode)
		if err != nil {
			return 0, 0, fmt.Errorf("device name store at %#x: %w", module+at, err)
		}

		lastUsedDeviceName, store := inst.Args[0].(x86asm.Mem)
		if inst.Op == x86asm.MOV && store {
			return uintptr(getName.Disp), uintptr(lastUsedDeviceName.Disp), nil
		}

		at += uintptr(inst.Len)
	}
}

func (m *MixedInput) patchMouseDeviceName(module uintptr, image []byte, typeName string, getNameSlotOffset uintptr, patch *hook.TablePatch) error {
	table, err := hook.MethodTable(module, typeName)
	if err != nil {
		return err
	}

	entries := hook.MethodTableEntries(module, image, table)

	index := int(getNameSlotOffset / unsafe.Sizeof(uintptr(0)))
	if index >= len(entries) {
		return fmt.Errorf("%w: %s slot %d of %d", ErrGetNameSlotOutsideTable, typeName, index, len(entries))
	}

	err = patch.Apply(table+getNameSlotOffset, entries[index], syscall.NewCallback(m.mouseDeviceName(patch)))
	if err != nil {
		return fmt.Errorf("%s GetName: %w", typeName, err)
	}

	return nil
}

func rootMenuDisplacement(module uintptr, image []byte, rootMenuLoad uintptr) (uintptr, error) {
	movInitData, err := x86asm.Decode(image[rootMenuLoad-module:], longMode)
	if err != nil {
		return 0, fmt.Errorf("OpenRootMenu root menu load at %#x: %w", rootMenuLoad, err)
	}

	load := rootMenuLoad + uintptr(movInitData.Len)

	inst, err := x86asm.Decode(image[load-module:], longMode)
	if err != nil {
		return 0, fmt.Errorf("OpenRootMenu root menu load at %#x: %w", load, err)
	}

	rootMenu, ok := inst.Args[1].(x86asm.Mem)
	if !ok {
		return 0, fmt.Errorf("%w: %#x", ErrRootMenuLoadDisagrees, load)
	}

	return uintptr(rootMenu.Disp), nil
}

func (m *MixedInput) shouldMixInput() bool {
	guiManager := m.guiManager.Load()

	return guiManager == 0 || *(*uintptr)(unsafe.Pointer(guiManager + m.rootMenuOffset)) == 0
}
