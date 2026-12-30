# Architecture

AyanDict is a Go application with a Qt desktop front end and an optional web
front end. Both front ends share the same dictionary engine, configuration and
user state, so the same dictionaries and settings work in desktop and web-only
(`cmd/ayandict-web`) and non-GUI (`cmd/ayandict-nogui`) builds.

The diagrams below live in `doc/arch/*.drawio` and are rendered to AVIF with
`make -C doc/arch avif`.

## High-Level Architecture

![High-Level Architecture](https://raw.githubusercontent.com/ilius/ayandict/refs/heads/v3/doc/arch/high-level.avif)

AyanDict can be driven by a desktop user, a web browser, or local CLI/API
clients. The Qt desktop application and the web server are two front ends over
a single dictionary engine; the local IPC server provides single-instance
behaviour and control of the running GUI. Dictionaries are read from StarDict
files, while configuration and user state are kept in per-user files.

## Core & Data Internals

![Core & Data Internals](https://raw.githubusercontent.com/ilius/ayandict/refs/heads/v3/doc/arch/core-data.avif)

`pkg/dictmgr` is the shared dictionary engine: it discovers dictionaries and
their per-dictionary settings, runs the different search modes, looks up
entries and renders article HTML (including random entries, word links and
dictionary resource URLs). StarDict parsing is delegated to the external
`go-stardict` and `go-dict-commons` libraries. Formatting helpers in
`pkg/headerlib`, `pkg/html` and `pkg/wordwrap` build result headers and clean
up definition HTML. History and query frequency are stored by `pkg/activity`
(`history.json`, `frequent.json`), favorites by `pkg/favorites`, and all of
these sit alongside dictionary settings and cache files in the user state
directories.

## GUI Internals

![GUI Internals](https://raw.githubusercontent.com/ilius/ayandict/refs/heads/v3/doc/arch/gui-internals.avif)

`pkg/application` coordinates the desktop app: it owns the main window state,
drives the query flow, manages tabs and reloads configuration. The main window
and query UI (`pkg/resultlist`, `pkg/resulttree`) feed an article view
(`pkg/articleview`) with HTML rendering, word links, in-page search and audio
playback. Scan Popup (`pkg/scanpopup`), dialogs, tray icon and desktop widget
complete the interface, while history, most-frequent and favorites tabs are
backed by `pkg/frequencytable` and `pkg/favoritebutton`. Keyboard shortcuts,
clipboard/selection handling, and local socket commands are handled as input
events.

## Infrastructure Internals

![Infrastructure Internals](https://raw.githubusercontent.com/ilius/ayandict/refs/heads/v3/doc/arch/infrastructure.avif)

`pkg/config` loads and reloads `config.toml` and applies defaults, including
private mode. `pkg/ospaths` resolves platform-specific config, cache and state
directories and embedded resources (`pkg/resources`). Logging uses `slog` with
`pkg/slogcolor` and surfaces errors in the GUI. Platform tweaks (fonts, window
utilities and settings) live in `pkg/qplatform` and `pkg/qtcommon`, with
platform variants for Linux, Windows and macOS. `pkg/audiocache` downloads,
caches and plays audio through mpv or Qt Multimedia, and shared utilities cover
HTML handling, word wrapping, rune width, Soundex and MP3 duration.

## Web & Local IPC Internals

![Web & Local IPC Internals](https://raw.githubusercontent.com/ilius/ayandict/refs/heads/v3/doc/arch/web-ipc.avif)

The web server (`pkg/webserver`) exposes the embedded web UI and JSON API
(`/api/query`, `/api/random`, `/dict-res/`) using the shared `pkg/dictmgr`
engine and DTOs from `pkg/jsonapi`. The web UI is vanilla JavaScript with no
build step, and `pkg/webclient` probes `/app-name` to detect an already running
local server. In parallel, the GUI runs a `QLocalServer` (Unix socket or Windows
named pipe) that handles commands such as `ping`, `query`, `mainquery`,
`scanpopup` and `statusicon`. Both APIs return the same result structures; see
[HTTP and Local Socket API](../api.md) for endpoints, parameters and examples.
