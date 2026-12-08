# Witcher3RemasteredMixedInput

CDPR, in their infinite wisdom, decided to break Mixed-Input with the remaster....

Mixed input for [The Witcher 3: Remastered](hhttps://store.steampowered.com/app/292030/The_Witcher_3_Wild_Hunt_Remastered/):
use a gamepad and mouse **at the same time**, without the game switching between them.

- Mouse input no longer switches the game to keyboard/mouse mode. Keyboard input still does.
- While in gamepad mode, mouse buttons, mouse look and the other keyboard/mouse bindings work alongside the gamepad.
- Mouse input no longer changes the last used device, so gamepad button prompts (e.g. PlayStation icons) stay.

## Installation

1. Download the latest release.
2. Extract it into the Witcher3 install directory, next to `<game_dir>/bin/x64_dx12/witcher3.exe`.

To uninstall, delete `dinput8.dll` and `Witcher3RemasteredMixedInput.dll` from the game directory.

## Logs

The log is written to `Witcher3RemasteredMixedInput.log` in the game directory.

For debugging, set these environment variables (e.g. in the launch options):

- `W3RMI_LOG_LEVEL`: `trace`, `debug`, `info` (default), `warn` or `error`
- `W3RMI_LOG_CONSOLE=1`: opens a console window showing the log

## How it works

- `dinput8.dll` is a small proxy loader (`loader/`).
  It forwards DirectInput to the real system `dinput8.dll`
  and, inside `<game_dir>/bin/x64_dx12/witcher3.exe` only, loads `Witcher3RemasteredMixedInput.dll`.
  Set env `W3RMI_SUPPRESS_LOADING` to skip loading it.
- `Witcher3RemasteredMixedInput.dll` is the mod, written in Go (`-buildmode=c-shared`).
  It finds game code by byte signatures and patches/detours it (`hook/`, `pattern/`, `mod/`).

## Building

Requirements (Windows): Go, [just](https://github.com/casey/just), CMake + MSVC (or LLVM-MinGW/LLVM-UCRT),
a cgo C compiler (e.g. LLVM-MinGW/LLVM-UCRT), and
[goversioninfo](https://github.com/josephspurrier/goversioninfo).

```sh
just build            # Debug build into dist/
just build Release    # Release build
just deploy           # Build and copy into the game directory (W3RMI_GAME_DIR)
just test             # Tests; signature tests run against witcher3.exe when found
just lint
```

Signature tests look for `witcher3.exe` in the default Steam library, or in `W3RMI_GAME_DIR`.

## License

[GPL-3.0](LICENSE.txt)

## LLMs

This project uses partial copies of my own (human written) code from other projects...
However, tha game specific parts of it are also LLM-slop. So, yeah, whatever ¯\\\_(ツ)_/¯  

You don't have to like it, and I don't like it either.  
However, when you just want to play the damn game, I don't see myself caring too much about making the effort myself...
