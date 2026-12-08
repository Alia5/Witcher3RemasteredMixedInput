# Witcher3RemasterdMixedInput

Mixed input for [The Witcher 3: Remastered](hhttps://store.steampowered.com/app/292030/The_Witcher_3_Wild_Hunt_Remastered/):
use a gamepad and mouse **at the same time**, without the game switching between them.

// EVerything below is copied from olöd and SUBJECT TO CHANGE / POSSIBLE INVALID (OR NOT! WE'LL SEE!!!!)

- Mouse input no longer switches the game to keyboard/mouse mode. Keyboard input still does.
- While in gamepad mode, mouse buttons, mouse look and the other keyboard/mouse bindings work alongside the gamepad.
- In gamepad mode, mouse look follows the gamepad "invert camera" setting.

## Installation

1. Download the latest release.
2. Extract it into the Enshrouded install directory, next to `enshrouded.exe`.
3. **Steam Deck / Linux (Proton) only:** set the game's launch options to

    ```text
    WINEDLLOVERRIDES="dinput8=n,b" %command%
    ```

To uninstall, delete `dinput8.dll` and `Witcher3RemasterdMixedInput.dll` from the game directory.

## Logs

The log is written to `Witcher3RemasterdMixedInput.log` in the game directory.

For debugging, set these environment variables (e.g. in the launch options):

- `W3RMI_LOG_LEVEL`: `trace`, `debug`, `info` (default), `warn` or `error`
- `W3RMI_LOG_CONSOLE=1`: opens a console window showing the log

## How it works

- `dinput8.dll` is a small proxy loader (`loader/`).
  It forwards DirectInput to the real system `dinput8.dll`
  and, inside `enshrouded.exe` only, loads `Witcher3RemasterdMixedInput.dll`.
  Set `W3RMI_SUPPRESS_LOADING` to skip loading it.
- `Witcher3RemasterdMixedInput.dll` is the mod, written in Go (`-buildmode=c-shared`).
  It finds game code by byte signatures and patches/detours it (`hook/`, `pattern/`, `mod/`).

## Building

Requirements (Windows): Go, [just](https://github.com/casey/just), CMake + MSVC (or LLVM-MinGW),
a cgo C compiler (e.g. LLVM-MinGW), and
[goversioninfo](https://github.com/josephspurrier/goversioninfo).

```sh
just build            # Debug build into dist/
just build Release    # Release build
just deploy           # Build and copy into the game directory (W3RMI_GAME_DIR)
just test             # Tests; signature tests run against enshrouded.exe when found
just lint
```

Signature tests look for `enshrouded.exe` in the default Steam library, or in `W3RMI_GAME_DIR`.

## License

[GPL-3.0](LICENSE.txt)

## LLMs

This project uses partial copies of my own (human written) code from other projects...
However, tha game specific parts of it are also LLM-slop. So, yeah, whatever ¯\\\_(ツ)_/¯
