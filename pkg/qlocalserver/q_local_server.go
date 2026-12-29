package qlocalserver

import (
	"bytes"
	"encoding/json"
	"html/template"
	"log/slog"
	"strings"
	"unicode/utf8"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/appinfo"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr"
	"github.com/ilius/ayandict/v3/pkg/headerlib"
	"github.com/ilius/ayandict/v3/pkg/jsonapi"
	"github.com/ilius/ayandict/v3/pkg/utils"
	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/network"
)

const (
	socket_connect_timeout    = 200  // ms
	socket_ping_timeout       = 200  // ms
	socket_write_timeout      = 1000 // ms
	scan_popup_stream_timeout = 500  // ms
	max_buffer_size           = 512  // max socket buffer size in bytes

	s_ping               = "ping"
	s_pong               = "pong"
	s_scanPopup          = "scanpopup:"          // open Scan Popup window with given query
	s_statusIconActivate = "statusicon:activate" // simulate clicking on status/tray icon
	s_query              = "query:"              // query and send results in json over socket
	s_mainquery          = "mainquery:"          // open main win with given query
	query_limit          = 10                    // max result counts for query json API (query:)

	max_query_size = max_buffer_size - len(s_scanPopup) // 502 bytes max query size
)

type PopupIface interface {
	Query(query string)
	IsClosed() bool
}

type ApplicationIface interface {
	QueryMain(query string)
	ScanPopup(query string, prev PopupIface) PopupIface
	StatusIconActivate()
}

const sockerResultFlags = uint32(
	common.ResultFlag_FixAudio |
		common.ResultFlag_FixFileSrc |
		common.ResultFlag_Web,
)

var headerTpl *template.Template

func SetHeaderTemplate(tpl *template.Template) {
	headerTpl = tpl
}

func StartLocalSocketServer(
	conf *config.Config,
	app ApplicationIface,
) bool {
	server := network.NewQLocalServer()
	if !server.Listen(appinfo.LOCAL_SOCKET_NAME) {
		return false
	}
	server.OnNewConnection(func() {
		conn := server.NextPendingConnection()
		if conn == nil {
			return
		}
		c := &localConnection{
			conf: conf,
			conn: conn,
			app:  app,
		}
		c.timer = qt.NewQTimer2(conn.QObject)
		c.timer.SetSingleShot(true)
		c.timer.OnTimeout(c.onTimeout)
		conn.OnReadyRead(func() {
			c.readAvailable()
		})
		conn.OnDisconnected(func() {
			c.handleDisconnected()
		})
	})
	return true
}

type localConnection struct {
	conf         *config.Config
	conn         *network.QLocalSocket
	app          ApplicationIface
	buffer       []byte
	currentPopup PopupIface
	lastQuery    string
	timer        *qt.QTimer
	closed       bool
}

func truncateQuery(query string, maxBytes int) string {
	if len(query) <= maxBytes {
		return query
	}
	query = query[:maxBytes]
	for len(query) > 0 && !utf8.ValidString(query) {
		query = query[:len(query)-1]
	}
	return query
}

func (c *localConnection) readAvailable() {
	data := c.conn.ReadAll()
	if len(data) == 0 {
		return
	}
	if len(c.buffer) < max_buffer_size {
		available := max_buffer_size - len(c.buffer)
		if len(data) > available {
			data = data[:available]
		}
		c.buffer = append(c.buffer, data...)
	}
	c.processBuffer()
}

func (c *localConnection) onTimeout() {
	if c.closed {
		return
	}
	if len(c.buffer) > 0 && !bytes.HasPrefix(c.buffer, []byte(s_scanPopup)) {
		line := strings.TrimSpace(string(c.buffer))
		if line != "" {
			dispatchLocalCommand(c.conf, c.conn, line, c.app)
		}
	}
	c.buffer = nil
	c.currentPopup = nil
	c.lastQuery = ""
}

func (c *localConnection) processBuffer() {
	for !c.closed && len(c.buffer) > 0 {
		trimmed := bytes.TrimLeft(c.buffer, " \t\r\n")
		if len(trimmed) == 0 {
			c.buffer = nil
			return
		}
		c.buffer = trimmed

		if bytes.HasPrefix(c.buffer, []byte(s_scanPopup)) {
			afterPrefix := c.buffer[len(s_scanPopup):]
			queryStart := bytes.TrimLeft(afterPrefix, " \t\r\n")
			leadingTrimmedLen := len(afterPrefix) - len(queryStart)

			idx := bytes.IndexByte(queryStart, '\n')
			if idx >= 0 {
				query := strings.TrimSpace(string(queryStart[:idx]))
				query = strings.Trim(query, utils.Punctuation)
				query = truncateQuery(query, max_query_size)
				if query != "" && query != c.lastQuery {
					c.lastQuery = query
					if c.conf.ScanPopupAPI && c.app != nil {
						c.currentPopup = c.app.ScanPopup(query, c.currentPopup)
					}
				}
				if c.timer != nil {
					c.timer.Stop()
				}
				consumed := len(s_scanPopup) + leadingTrimmedLen + idx + 1
				c.buffer = c.buffer[consumed:]
				c.currentPopup = nil
				c.lastQuery = ""
				continue
			}

			// No newline yet
			query := strings.TrimSpace(string(queryStart))
			query = strings.Trim(query, utils.Punctuation)
			query = truncateQuery(query, max_query_size)
			if query != "" && query != c.lastQuery {
				c.lastQuery = query
				if c.conf.ScanPopupAPI && c.app != nil {
					c.currentPopup = c.app.ScanPopup(query, c.currentPopup)
				}
			}
			if c.timer != nil {
				c.timer.Start(scan_popup_stream_timeout)
			}
			return
		}

		// Non-scanpopup command: look for newline
		idx := bytes.IndexByte(c.buffer, '\n')
		if idx < 0 {
			if c.timer != nil {
				c.timer.Start(scan_popup_stream_timeout)
			}
			return
		}
		line := strings.TrimSpace(string(c.buffer[:idx]))
		c.buffer = c.buffer[idx+1:]
		if line == "" {
			continue
		}
		if c.timer != nil {
			c.timer.Stop()
		}
		dispatchLocalCommand(c.conf, c.conn, line, c.app)
	}
}

func (c *localConnection) handleDisconnected() {
	if c.closed {
		return
	}
	if c.timer != nil {
		c.timer.Stop()
	}
	if data := c.conn.ReadAll(); len(data) > 0 {
		if len(c.buffer) < max_buffer_size {
			available := max_buffer_size - len(c.buffer)
			if len(data) > available {
				data = data[:available]
			}
			c.buffer = append(c.buffer, data...)
		}
		c.processBuffer()
	}
	if len(c.buffer) > 0 && !bytes.HasPrefix(c.buffer, []byte(s_scanPopup)) {
		line := strings.TrimSpace(string(c.buffer))
		if line != "" {
			dispatchLocalCommand(c.conf, c.conn, line, c.app)
		}
	}
	c.buffer = nil
	c.currentPopup = nil
	c.lastQuery = ""
	c.closed = true
	c.conn.DeleteLater()
}

func (c *localConnection) close() {
	if c.closed {
		return
	}
	c.closed = true
	if c.timer != nil {
		c.timer.Stop()
	}
	c.conn.Flush()
	for c.conn.BytesToWrite() > 0 {
		if !c.conn.WaitForBytesWritten(socket_write_timeout) {
			break
		}
	}
	c.conn.DisconnectFromServer()
	c.conn.DeleteLater()
}

func writeLine(conn *network.QLocalSocket, data []byte) {
	line := make([]byte, len(data)+1)
	copy(line, data)
	line[len(data)] = '\n'
	if n := conn.Write2(line); n != int64(len(line)) {
		slog.Error("error writing to local socket", "written", n, "expected", len(line))
	}
}

func dispatchLocalCommand(
	conf *config.Config,
	conn *network.QLocalSocket,
	cmd string,
	app ApplicationIface,
) {
	slog.Debug("LocalSocketServer: received:", "data", cmd)
	if cmd == s_ping {
		writeLine(conn, []byte(s_pong))
	} else if strings.HasPrefix(cmd, s_scanPopup) {
		if conf.ScanPopupAPI && app != nil {
			query := strings.TrimSpace(cmd[len(s_scanPopup):])
			query = strings.Trim(query, utils.Punctuation)
			query = truncateQuery(query, max_query_size)
			if query != "" {
				app.ScanPopup(query, nil)
			}
		}
	} else if cmd == s_statusIconActivate {
		if app != nil {
			app.StatusIconActivate()
		}
	} else if strings.HasPrefix(cmd, s_mainquery) {
		if app != nil {
			query := strings.TrimSpace(cmd[len(s_mainquery):])
			query = truncateQuery(query, max_query_size)
			app.QueryMain(query)
		}
	} else if strings.HasPrefix(cmd, s_query) {
		query := strings.TrimSpace(cmd[len(s_query):])
		query = truncateQuery(query, max_query_size)
		apiQuery(conf, conn, query)
	} else {
		slog.Warn("server: unsupported command", "cmd", cmd)
	}
}

func encodeResults(raw_results []common.SearchResultIface) ([]jsonapi.Result, error) {
	results := make([]jsonapi.Result, len(raw_results))
	for i, res := range raw_results {
		header, err := headerlib.GetHeader(
			headerTpl,
			res,
			200, // maxTermsTextLength
		)
		if err != nil {
			return nil, err
		}
		results[i] = jsonapi.Result{
			DictName:        res.DictName(),
			Terms:           res.Terms(),
			DefinitionsHTML: res.DefinitionsHTML(),
			EntryIndex:      res.EntryIndex(),
			Score:           res.Score(),
			HeaderHTML:      header,
		}
		// entry.ResourceDir()
	}
	return results, nil
}

func apiQuery(conf *config.Config, conn *network.QLocalSocket, cmd string) {
	sendError := func(msg string) {
		slog.Error("error in socketQuery", "err", msg)
		data, err := json.Marshal(jsonapi.ErrorResponse{Error: msg})
		if err != nil {
			slog.Error("error in json.Marshal", "err", err)
		} else {
			writeLine(conn, data)
		}
	}
	modeName, query, ok := strings.Cut(cmd, ":")
	if !ok {
		sendError("invalid number of parts")
		return
	}
	mode, ok := dictmgr.SearchModeByName(modeName)
	if !ok {
		sendError("invalid mode")
		return
	}
	raw_results := dictmgr.LookupHTML(query, conf, mode, sockerResultFlags, query_limit)
	// pass resultFlags to LookupHTML
	results, err := encodeResults(raw_results)
	if err != nil {
		sendError(err.Error())
		return
	}
	data, err := json.Marshal(results)
	if err != nil {
		sendError(err.Error())
		return
	}
	writeLine(conn, data)
}

func PingLocalServer() bool {
	socket := sendToLocalServer([]byte(s_ping))
	if socket == nil {
		return false
	}
	defer closeSocket(socket)
	if !socket.WaitForReadyRead(socket_ping_timeout) {
		slog.Error("got no response from ping")
		return false
	}
	data := socket.ReadAll()
	dataStr := strings.TrimSpace(string(data))
	if dataStr != s_pong {
		slog.Error("got bad response from ping", "dataStr", dataStr, "data", data)
		return false
	}
	slog.Debug("---- got response from ping", "dataStr", dataStr, "data", data)
	return true
}

func SendQueryToLocalServer(query string) bool {
	socket := sendToLocalServer([]byte(s_mainquery + query))
	if socket == nil {
		slog.Error("Time out while waiting for connection")
		return false
	}
	closeSocket(socket)
	return true
}

func closeSocket(socket *network.QLocalSocket) {
	socket.DisconnectFromServer()
	socket.DeleteLater()
}

func sendToLocalServer(data []byte) *network.QLocalSocket {
	socket := network.NewQLocalSocket()
	slog.Info("connecting to server", "name", appinfo.LOCAL_SOCKET_NAME)
	socket.ConnectToServerWithName(appinfo.LOCAL_SOCKET_NAME)
	slog.Info("waiting for connection")
	if !socket.WaitForConnectedWithMsecs(socket_connect_timeout) {
		socket.DeleteLater()
		return nil
	}
	payload := make([]byte, len(data)+1)
	copy(payload, data)
	payload[len(data)] = '\n'
	slog.Info("writing data", "data", data)
	if n := socket.Write2(payload); n != int64(len(payload)) {
		slog.Error("error writing to local socket", "written", n, "expected", len(payload))
		closeSocket(socket)
		return nil
	}
	socket.Flush()
	for socket.BytesToWrite() > 0 {
		if !socket.WaitForBytesWritten(socket_write_timeout) {
			slog.Error("timeout while waiting for local socket write")
			closeSocket(socket)
			return nil
		}
	}
	return socket
}
