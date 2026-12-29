# HTTP and Local Socket API

AyanDict exposes two APIs:

- an HTTP API served by the web server (enabled with `web_enable = true`), and
- a local socket API provided by the GUI application for controlling a running instance and querying dictionaries from local scripts.

Both APIs return search results using the same JSON structures.

## JSON result format

Search results are returned as JSON. The exact set of fields depends on the endpoint, but result objects have this shape:

```json
{
  "dictName": "WordNet",
  "terms": ["language"],
  "definitionsHTML": ["<b>language</b> ..."],
  "entryIndex": 123,
  "score": 100,
  "header_html": "<b>WordNet</b> ..."
}
```

Fields:

- `dictName`: name of the dictionary containing the entry.
- `terms`: entry headwords/terms.
- `definitionsHTML`: array of HTML definition fragments.
- `entryIndex`: index of the entry in the dictionary.
- `score`: search match score (0-100).
- `header_html`: formatted result header, rendered from `header_template` (empty for `/api/random`).

Errors are returned as:

```json
{"error": "missing query"}
```

## Web server API

The web server is started by the GUI application when `web_enable = true`, by the `ayandict-nogui` build, or by the `ayandict-web` build (which always enables the web interface).

It listens on `127.0.0.1:<port>` where `<port>` is the first value of `local_server_ports` (default `8357`). If `web_expose = true` (or the `ayandict-web` binary is run with `-expose`), it listens on `:<port>` and is accessible from other hosts.

### Endpoints

#### `GET /app-name`

Always available, even when `web_enable = false`. Returns the plain-text application name (`ayandict`). It is used by local clients to detect a running AyanDict web server.

#### `GET /`

Available when `web_enable = true`. Serves the web interface HTML page.

#### `GET /web/<path>`

Available when `web_enable = true`. Serves embedded static web assets (HTML, CSS, JavaScript, images) with ETag revalidation and gzip compression for text assets.

#### `GET|POST /api/query`

Available when `web_enable = true`. Searches dictionaries and returns a JSON array of result objects (or an error object).

Parameters (query string or form data):

- `query` (required): the search text.
- `mode` (optional): search mode. Defaults to `fuzzy`. Supported values:
  - `fuzzy`
  - `startWith`
  - `regex`
  - `glob`
  - `wordMatch`
  - `soundex` (requires `soundex_words_file` to be configured)
- `qt` (optional): set to `5` or `6` to format results for embedding in a Qt `QTextBrowser` (enables word-link fixing, color mapping and Qt-specific HTML handling). Any other value is an error.
- `limit` (optional): maximum number of results. `0` or omitted uses the `max_results_total` configuration value.

Example:

```sh
curl 'http://127.0.0.1:8357/api/query?query=language&mode=fuzzy&limit=5'
```

#### `GET|POST /api/random`

Available when `web_enable = true`. Returns a single random result object (not an array) from a random dictionary entry. It has no parameters. `header_html` is an empty string in this response.

Example:

```sh
curl 'http://127.0.0.1:8357/api/random'
```

#### `GET /dict-res/`

Available when `web_enable = true`. Serves a dictionary resource file (for example an image or audio file referenced by a definition). This is the URL form generated in `definitionsHTML` when results are produced for the web.

Parameters:

- `dictName` (required): name of the dictionary.
- `path` (required): path of the resource relative to the dictionary's resource directory.

Missing parameters, unknown dictionaries or missing files return a plain-text error message.

Example:

```sh
curl 'http://127.0.0.1:8357/dict-res/?dictName=WordNet&path=res/some.png'
```

## Local socket API

The GUI application (the regular `ayandict` binary) listens on a Qt `QLocalServer` named `ayandict-UID`, where `UID` is the current user ID. On Unix systems this is the Unix domain socket `/tmp/ayandict-UID`; on Windows it is a named pipe. The socket exists only while AyanDict is running.

For most Linux distributions where default user's UID is 1000, the socket file for this user would be `/tmp/ayandict-1000`.

Commands are plain-text strings. The socket buffer is limited to 512 bytes per connection, and queries are limited to 502 bytes (the buffer size minus the command prefix; truncated to valid UTF-8).

Commands may be terminated by a newline (`\n`). For `scanpopup:<query>`, the popup is displayed as soon as query data arrives from the socket without waiting for a newline. If continuation data arrives before a newline (or without one), the same popup updates dynamically (similar to search-on-type). If no newline is received within 500 ms, the server resets the command buffer and waits for the next command.

### Commands

#### `ping`

Responds with `pong`. Useful for checking whether AyanDict is running.

```sh
echo ping | socat - UNIX-CONNECT:/tmp/ayandict-$UID
```

#### `scanpopup:<query>`

Opens a Scan Popup window and searches for `<query>` (up to 502 bytes). No response is sent. This command is ignored unless `scan_popup_api = true` (the default). The tray icon menu's "Scan via API" option toggles the same setting. The popup opens immediately when query data arrives, and continuation chunks dynamically update the open popup.

```sh
printf 'scanpopup:hello\n' | socat - UNIX-CONNECT:/tmp/ayandict-$UID
```

#### `mainquery:<query>`

Shows the main window and searches for `<query>`. No response is sent.

```sh
printf 'mainquery:hello\n' | socat - UNIX-CONNECT:/tmp/ayandict-$UID
```

#### `statusicon:activate`

Simulates clicking the status/tray icon (typically showing or hiding the main window). No response is sent.

#### `query:<mode>:<query>`

Searches dictionaries and writes a JSON array of result objects to the connection (or an error object on failure). `<mode>` uses the same names as the web API (`fuzzy`, `startWith`, `regex`, `glob`, `wordMatch`, `soundex`). The query text is limited to the current dictionaries and the response contains at most 10 results. `<query>` may contain colons; only the first colon after `<mode>` separates it from the mode.

```sh
printf 'query:fuzzy:hello\n' | socat -t 5 - UNIX-CONNECT:/tmp/ayandict-$UID
```

Example response:

```json
[
  {
    "dictName": "WordNet",
    "terms": ["hello"],
    "definitionsHTML": ["..."],
    "entryIndex": 42,
    "score": 100,
    "header_html": "..."
  }
]
```

Unsupported commands are logged by the application and produce no response.

### Buffer limits and timeouts

#### Buffer and query size limits

- **Receive buffer limit (512 bytes)**: The per-connection socket receive buffer is capped at 512 bytes. Incoming data exceeding this buffer capacity is truncated.
- **Maximum query size (502 bytes)**: Query strings (`scanpopup:`, `mainquery:`, `query:`) are limited to 502 bytes (the 512-byte buffer minus the 10-byte `scanpopup:` command prefix). If a query exceeds this limit, it is truncated to the nearest valid UTF-8 character boundary.

#### Server timeouts

- **Command stream / idle timeout (500 ms)**: If a command does not end with a newline (`\n`), the server resets the command buffer to accept the next command if no newline arrives within 500 ms. For `scanpopup:<query>`, the popup displays immediately upon receiving initial query data, and any continuation chunks arriving within 500 ms dynamically update the open popup (similar to search-on-type).
- **Socket write timeout (1000 ms)**: When writing responses back to the client (such as `pong` for `ping` or JSON results for `query:<mode>:<query>`), the server allows up to 1000 ms for buffered bytes to be written before disconnecting.

#### Client timeouts

- **Connection timeout (200 ms)**: Built-in local client helpers (`PingLocalServer`, `SendQueryToLocalServer`) wait up to 200 ms to connect to the local socket before treating it as unavailable.
- **Ping response timeout (200 ms)**: Built-in ping helpers wait up to 200 ms for the `pong` reply.
- **Script client timeouts**: Helper scripts in `cmd/` use `socat` or `nc` with a 5-second timeout for dictionary JSON queries (`query:`) on Unix, and a 1-second connection timeout for named pipes on Windows.
