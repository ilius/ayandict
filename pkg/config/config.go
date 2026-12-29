package config

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/BurntSushi/toml"
)

const fileName = "config.toml"

var mutex sync.Mutex

var PrivateMode = false

func init() {
	dir := GetConfigDir()
	err := os.MkdirAll(dir, 0o755)
	if err != nil {
		slog.Error("error in MkdirAll: " + err.Error())
	}
}

type LoggingConfig struct {
	NoColor bool   `toml:"no_color" doc:"Disable log colors"`
	Level   string `toml:"level" doc:"Log level"`
}

type Config struct {
	Logging LoggingConfig `toml:"logging" doc:"Logging config"`

	DirectoryList []string `toml:"directory_list" doc:"List of dictionary directory paths (absolute or relative to home)"`

	Style string `toml:"style" doc:"Path to application stylesheet file (.qss)"`

	ArticleStyle string `toml:"article_style" doc:"Path to article stylesheet file (.css)"`

	SoundexWordsFile string `toml:"soundex_words_file" doc:"Soundex words file"`

	FontFamily string `toml:"font_family" doc:"Application font family"`
	FontSize   int    `toml:"font_size" doc:"Application font size"`

	SearchOnType          bool `toml:"search_on_type" doc:"Enable/disable search-on-type"`
	SearchOnTypeMinLength int  `toml:"search_on_type_min_length" doc:"Minimum query length for search-on-type"`
	SearchOnTypeOnRegex   bool `toml:"search_on_type_on_regex" doc:"Enable/disable search-on-type in Regex mode"`

	HeaderTemplate string `toml:"header_template" doc:"HTML template for header (dict name + entry terms)"`
	HeaderWordWrap bool   `toml:"header_word_wrap" doc:"Enable word-wrapping for header (dict name + entry terms)"`

	HistoryDisable  bool `toml:"history_disable" doc:"Disable history"`
	HistoryAutoSave bool `toml:"history_auto_save" doc:"Auto-save history on every new record"`
	HistoryMaxSize  int  `toml:"history_max_size" doc:"Maximum size for history"`

	MostFrequentDisable  bool `toml:"most_frequent_disable" doc:"Disable keeping Most Frequent queries"`
	MostFrequentAutoSave bool `toml:"most_frequent_auto_save" doc:"Auto-save Most Frequent queries"`
	MostFrequentMaxSize  int  `toml:"most_frequent_max_size" doc:"Maximum size for Most Frequent queries"`

	FavoriteButtonImage string `toml:"favorite_button_image" doc:"Image file name for favorite button. Try favorite-blue-64.png for color blindness"`

	FavoriteButtonHue int `toml:"favorite_button_hue" doc:"Color hue for favorite button in scan popup (120=green, 240=blue, 0=red)"`

	MaxResultsTotal int `toml:"max_results_total" doc:"Maximum number of search results"`

	ResultTree bool `toml:"result_tree" doc:"Use a tree (instead of list) to show results (terms as children)"`

	RandomFavoriteSearchMode string `toml:"random_favorite_search_mode" doc:"Search mode for Random Favorite"`

	StartHidden bool `toml:"start_hidden" doc:"Hide main window on startup (if tray icon is available)"`

	DesktopWidget bool `toml:"desktop_widget" doc:"Desktop Widget: enable"`
	// DesktopWidgetBypassWindowManager bool `toml:"desktop_widget_bypass_window_manager" doc:"Desktop Widget: bypass window manager"`

	DesktopWidgetClickTime int `toml:"desktop_widget_click_time" doc:"Desktop Widget: max click time in millisecond"`

	ScanPopupClipboard     bool   `toml:"scan_popup_clipboard" doc:"Scan Popup: activate on copy to clipboard"`
	ScanPopupSelection     bool   `toml:"scan_popup_selection" doc:"Scan Popup: activate on selection"`
	ScanPopupAPI           bool   `toml:"scan_popup_api" doc:"Scan Popup: activate via API (socket/pipe)"`
	ScanPopupWindowsHotkey string `toml:"scan_popup_windows_hotkey" doc:"Scan Popup: global hotkey on Windows (e.g. 'Ctrl+C,Ctrl+C' for double-copy, or 'Ctrl+Alt+Z' to copy and scan selection; empty to disable)"`
	ScanPopupMode          string `toml:"scan_popup_mode" doc:"Scan Popup: search mode"`
	ScanPopupMinScore      int    `toml:"scan_popup_min_score" doc:"Scan Popup: minimum score (0 to 100)"`
	ScanPopupWidth         int    `toml:"scan_popup_width" doc:"Scan Popup: window width"`
	ScanPopupHeight        int    `toml:"scan_popup_height" doc:"Scan Popup: window height"`
	ScanPopupMaxCount      int32  `toml:"scan_popup_max_count" doc:"Scan Popup: max number of windows"`
	ScanPopupHistory       bool   `toml:"scan_popup_history" doc:"Scan Popup: add to history"`

	ScanPopupHeaderIcons    bool   `toml:"scan_popup_header_icons" doc:"Scan Popup: use icons for header buttons"`
	ScanPopupHeaderTemplate string `toml:"scan_popup_header_template" doc:"Scan Popup: HTML template for header (dict name and score)"`
	ScanPopupTermsStyle     string `toml:"scan_popup_terms_style" doc:"Scan Popup: CSS style string for terms (font size and weight)"`

	ScanPopupFontSizeFactor float64 `toml:"scan_popup_font_size_factor" doc:"Scan Popup: font size factor (relative to app)"`

	ScanPopupBypassWindowManager bool `toml:"scan_popup_bypass_window_manager" doc:"Scan Popup: bypass window manager"`

	RandomFavoritePopupIntervalSeconds int `toml:"random_favorite_popup_interval_seconds" doc:"Show a random favorite term popup every N seconds (0 to disable)"`

	Audio bool `toml:"audio" doc:"Enable audio in article"`

	AudioMPV bool `toml:"audio_mpv" doc:"Use ‘mpv‘ command for playing audio"`

	AudioDownloadTimeout time.Duration `toml:"audio_download_timeout" doc:"Timeout for downloading audio files"`

	AudioAutoPlay int `toml:"audio_auto_play" doc:"Number of audio file to auto-play, set ‘0‘ to disable."`

	AudioAutoPlayWaitBetween time.Duration `toml:"audio_auto_play_wait_between" doc:"Wait time between multiple audio files on auto-play"`

	AudioAutoPlayMinScore uint8 `toml:"audio_auto_play_min_score" doc:"Minimum score for audio auto-play"`

	AudioVolume int `toml:"audio_volume" doc:"Volume for playing audio, 0 to 100 (% multiplied by dict-specific volume)"`

	EmbedExternalStylesheet bool `toml:"embed_external_stylesheet" doc:"Embed external stylesheet/css in article"`

	ResourceHttpDownloadTimeout time.Duration `toml:"resource_http_download_timeout" doc:"Timeout for downloading http/https resources in article"`

	ColorMapping map[string]string `toml:"color_mapping" doc:"Mapping for colors used in article"`

	XDXFAutoRTL        bool   `toml:"xdxf_auto_rtl" doc:"XDXF: Auto-detect and mark Right-to-Left text"`
	XDXFExamplePadding int    `toml:"xdxf_example_padding" doc:"XDXF: Padding for examples (in px)"`
	XDXFGramColor      string `toml:"xdxf_gram_color" doc:"XDXF: Grammar color"`
	XDXFLabelColor     string `toml:"xdxf_label_color" doc:"XDXF: Label color"`
	XDXFPronColor      string `toml:"xdxf_pron_color" doc:"XDXF: Pronunciation color"`
	XDXFUsageColor     string `toml:"xdxf_usage_color" doc:"XDXF: Usage label color"`

	LoadingPopupStyleStr string `toml:"loading_popup_style_str" doc:"Stylesheet (text) for 'Loading' popup"`

	ArticleZoomFactor float64 `toml:"article_zoom_factor" doc:"Zoom factor for article with mouse wheel or keyboard"`

	ArticleArrowKeys bool `toml:"article_arrow_keys" doc:"Use arrow keys to scroll through article (when focused)"`

	MiscButtonsVerticalPadding int `toml:"misc_buttons_vertical_padding" doc:"Misc buttons vertical padding"`

	ReduceMinimumWindowWidth bool `toml:"reduce_minimum_window_width" doc:"Use smaller buttons to reduce minimum width of window"`

	LocalServerPorts []string `toml:"local_server_ports" doc:"Ports for local server. Server runs on first port; Client tries all"`

	LocalClientTimeout time.Duration `toml:"local_client_timeout" doc:"Timeout for local web client"`

	WebEnable bool `toml:"web_enable" doc:"Set true/false and restart to enable/disable web service & web app"`
	WebExpose bool `toml:"web_expose" doc:"Expose web service & web app to outside (otherwise only available to 127.0.0.1)"`

	WebSearchOnType          bool `toml:"web_search_on_type" doc:"Web: Enable/disable search-on-type"`
	WebSearchOnTypeMinLength int  `toml:"web_search_on_type_min_length" doc:"Web: Minimum query length for search-on-type"`
	WebSearchOnTypeOnRegex   bool `toml:"web_search_on_type_on_regex" doc:"Web: Enable/disable search-on-type in Regex mode"`

	WebShowPoweredBy bool `toml:"web_show_powered_by" doc:"Show 'Powered By ...' footer in web."`

	SearchWorkerCount int `toml:"search_worker_count" doc:"The number of workers / goroutines used for search"`

	SearchTimeout time.Duration `toml:"search_timeout" doc:"Timeout for search on each dictionary. Only works if ‘search_worker_count > 1‘"`
}

const defaultHeaderTemplate = `<b><font color='#55f'>{{.DictName}}</font></b>
<font color='#777'> [Score: %{{.Score}}]</font>
{{if .ShowTerms }}
<span dir="ltr" style="font-size: xx-large;font-weight:bold;">
{{ index .Terms 0 }}
</span>
{{range slice .Terms 1}}
<span dir="ltr" style="font-size: large;font-weight:bold;">
	<span style="color:#ff0000;font-weight:bold;"> │ </span>
	{{ . }}
</span>
{{end}}
{{end}}`

func Default() *Config {
	return &Config{
		Logging: LoggingConfig{
			NoColor: false,
			Level:   "info",
		},
		DirectoryList: []string{
			".stardict/dic",
		},

		Style: "",

		ArticleStyle: "",

		FontFamily: "",
		FontSize:   0,

		SearchOnType:          false,
		SearchOnTypeMinLength: 3,
		SearchOnTypeOnRegex:   false,

		HeaderTemplate: defaultHeaderTemplate,
		HeaderWordWrap: true,

		HistoryDisable:  false,
		HistoryAutoSave: true,
		HistoryMaxSize:  100,

		MostFrequentDisable:  false,
		MostFrequentAutoSave: true,
		MostFrequentMaxSize:  100,

		FavoriteButtonImage: "favorite-green-64.png",

		FavoriteButtonHue: 120,

		MaxResultsTotal: 40,

		ResultTree: false,

		RandomFavoriteSearchMode: "wordMatch",

		StartHidden: false,

		DesktopWidget:          true,
		DesktopWidgetClickTime: 100,

		ScanPopupClipboard:     false,
		ScanPopupSelection:     false,
		ScanPopupAPI:           true,
		ScanPopupWindowsHotkey: "Ctrl+C,Ctrl+C",
		ScanPopupMode:          "fuzzy",
		ScanPopupMinScore:      0,
		ScanPopupWidth:         700,
		ScanPopupHeight:        400,
		ScanPopupMaxCount:      3,
		ScanPopupHistory:       true,

		ScanPopupHeaderIcons:    true,
		ScanPopupHeaderTemplate: `<span style='font-weight:200;'>{{.DictName}} [Score: %{{.Score}}]</span>`,
		ScanPopupTermsStyle:     `style="font-size:large;font-weight:bold;"`,

		ScanPopupFontSizeFactor: 0.8,

		ScanPopupBypassWindowManager: true,

		Audio: true,

		AudioMPV: false,

		AudioDownloadTimeout: 1000 * time.Millisecond,

		AudioAutoPlay:            1,
		AudioAutoPlayWaitBetween: 800 * time.Millisecond,
		AudioAutoPlayMinScore:    100,

		AudioVolume: 70,

		EmbedExternalStylesheet: false,

		ResourceHttpDownloadTimeout: 2 * time.Second,

		ColorMapping: map[string]string{},

		XDXFAutoRTL:        true,
		XDXFExamplePadding: 10,
		XDXFGramColor:      "green",
		XDXFLabelColor:     "darkblue",
		XDXFPronColor:      "gray",
		XDXFUsageColor:     "green",

		LoadingPopupStyleStr: "border: 1px solid red; background-color: #333; color: white",

		ArticleZoomFactor: 1.1,

		ArticleArrowKeys: false,

		MiscButtonsVerticalPadding: 5,

		ReduceMinimumWindowWidth: false,

		LocalServerPorts: []string{
			"8357",
		},

		LocalClientTimeout: 100 * time.Millisecond,

		WebEnable: false,
		WebExpose: false,

		WebSearchOnType:          false,
		WebSearchOnTypeMinLength: 3,
		WebSearchOnTypeOnRegex:   false,

		WebShowPoweredBy: true,

		SearchWorkerCount: 8,

		SearchTimeout: 5 * time.Second,
	}
}

func Path() string {
	_path := os.Getenv("CONFIG_FILE")
	if _path != "" {
		absPath, err := filepath.Abs(_path)
		if err == nil {
			return absPath
		} else {
			slog.Error("bad CONFIG_FILE", "CONFIG_FILE", _path, "err", err)
		}
	}
	return filepath.Join(GetConfigDir(), fileName)
}

func GetConfigDir() string {
	if os.Getenv("CONFIG_FILE") != "" {
		return filepath.Dir(Path())
	}
	return Paths.ConfigDir()
}

func loadFile() ([]byte, error) {
	mutex.Lock()
	defer mutex.Unlock()

	pathStr := Path()
	tomlBytes, err := os.ReadFile(pathStr)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return tomlBytes, nil
}

func Load() (*Config, error) {
	tomlBytes, err := loadFile()
	if err != nil {
		return nil, err
	}
	conf := Default()
	if tomlBytes != nil {
		_, err = toml.Decode(string(tomlBytes), conf)
		if err != nil {
			return nil, err
		}
	}
	if len(conf.LocalServerPorts) == 0 {
		return nil, errors.New("config local_server_ports must contain at least one port")
	}
	return conf, nil
}

func MustLoad() *Config {
	conf, err := Load()
	if err != nil {
		panic(err)
	}
	return conf
}
