# Scan Popup on Windows

"Scan Popup" is a small popup window that shows dictionary results for a word, without opening the main window. On Windows, AyanDict supports a built-in global hotkey like GoldenDict.

## Built-in global hotkey

The `scan_popup_windows_hotkey` config option registers a global hotkey on Windows directly inside AyanDict. The default is:

```toml
scan_popup_windows_hotkey = "Ctrl+C,Ctrl+C"
```

With the default:

- press `Ctrl+C` once to copy the selected text normally (the first copy is passed through to the focused application),
- press `Ctrl+C` again within 500 ms to open the Scan Popup for the copied text.

A single-chord hotkey copies the current selection by sending `Ctrl+C` to the focused application and then opens the Scan Popup. For example:

```toml
scan_popup_windows_hotkey = "Ctrl+Alt+Z"
```

Set `scan_popup_windows_hotkey = ""` to disable the global hotkey. The hotkey is implemented with the Windows `RegisterHotKey` API, so it does not start PowerShell or any helper script and responds immediately. Reloading the config re-registers the hotkey.

Supported hotkey syntax is up to two comma-separated chords, with modifiers `Ctrl`, `Alt`, `Shift`, `Win` and keys `A`-`Z`, `0`-`9`, `F1`-`F24`, or names such as `Space`, `Tab`, `Enter`, `Insert`, `Delete`, `Home`, `End`, `PageUp`, `PageDown`, and arrow keys.

Use the left `Ctrl` key when testing in VirtualBox: VirtualBox uses the right `Ctrl` key as its host key by default. Some keyboard layouts use `Ctrl+Alt` as AltGr and may prevent Windows from registering certain `Ctrl+Alt+<letter>` shortcuts; if a hotkey does not fire, try another combination.

The built-in `scan_popup_selection` option has no effect on Windows, because Qt reports that the clipboard does not support a separate selection mode on Windows. Set `scan_popup_clipboard = true` in `config.toml` (or toggle **Scan Clipboard** in the tray menu) if you want every `Ctrl+C` to open a popup automatically.

## Local socket API and query helper

While AyanDict is running, it also listens on a local named pipe and accepts a `scanpopup:<query>` command, which opens a Scan Popup for the given query.

On Windows, AyanDict's local server name is `ayandict-<SID>`, where `<SID>` is the current user's Windows security identifier (for example `S-1-5-21-...`), so the pipe path is:

```text
\\.\pipe\ayandict-S-1-5-21-...
```

The `cmd/windows/` directory provides [scan-query.bat](https://github.com/ilius/ayandict/blob/v3/cmd/windows/scan-query.bat), which takes a query from its first argument and sends it to that named pipe:

```bat
C:\path\to\ayandict\cmd\windows\scan-query.bat "hello world"
```

Using the local socket requires:

- AyanDict to be running (the pipe exists only while the program is running)
- The `scan_popup_api` config option to be enabled (default: `true`; it can also be toggled from the tray icon menu, "Scan via API")
- Windows PowerShell 5.1 or newer, which is included with Windows 10 and Windows 11; no extra packages are needed

The config file is at `%APPDATA%\AyanDict\config.toml`.
