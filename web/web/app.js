(() => {
	"use strict";

	const body = document.body;
	const config = {
		searchOnType: body.dataset.searchOnType === "true",
		searchOnTypeMinLength: Math.max(
			1,
			Number.parseInt(body.dataset.searchOnTypeMinLength || "3", 10) || 3,
		),
		searchOnTypeOnRegex: body.dataset.searchOnTypeOnRegex === "true",
	};

	const input = document.getElementById("lookup-input");
	const modeInput = document.getElementById("mode-input");
	const randomButton = document.getElementById("random-link");
	const resultList = document.getElementById("result-list");
	const content = document.getElementById("content");
	const headerLabel = document.getElementById("header-label");
	const statusElement = document.getElementById("status");
	const themeToggle = document.getElementById("theme-toggle");

	const MODES = new Set(Array.from(modeInput.options, (option) => option.value));
	const MODE_STORAGE_KEY = "ayandict.mode";
	const THEME_STORAGE_KEY = "ayandict.theme";
	const AUDIO_PLAYABLE = new Set([".mp3", ".wav", ".ogg", ".oga", ".opus"]);
	const AUDIO_UNSUPPORTED = new Set([".spx"]);

	let currentResults = [];
	let selectedIndex = -1;
	let activeController = null;
	let requestId = 0;
	let searchTimer = 0;
	let audioPlayer = null;
	let activeAudioLink = null;

	const themeQuery = window.matchMedia("(prefers-color-scheme: dark)");

	function readStorage(key) {
		try {
			return window.localStorage.getItem(key);
		} catch (_) {
			return null;
		}
	}

	function writeStorage(key, value) {
		try {
			window.localStorage.setItem(key, value);
		} catch (_) {}
	}

	function storedTheme() {
		const value = readStorage(THEME_STORAGE_KEY);
		return value === "light" || value === "dark" ? value : null;
	}

	function resolvedTheme() {
		return (
			document.documentElement.dataset.theme ||
			(themeQuery.matches ? "dark" : "light")
		);
	}

	function updateThemeButton() {
		if (!themeToggle) {
			return;
		}
		const next = resolvedTheme() === "dark" ? "light" : "dark";
		const label = next === "dark" ? "Dark" : "Light";
		themeToggle.textContent = label;
		themeToggle.setAttribute("aria-label", `Switch to ${next} theme`);
		themeToggle.title = `Switch to ${next} theme`;
	}

	function syncThemeFromStorage() {
		const theme = storedTheme();
		if (theme) {
			document.documentElement.dataset.theme = theme;
		} else {
			delete document.documentElement.dataset.theme;
		}
		updateThemeButton();
	}

	function sanitizeMode(mode) {
		return MODES.has(mode) ? mode : "fuzzy";
	}

	function storedMode() {
		const value = readStorage(MODE_STORAGE_KEY);
		return MODES.has(value) ? value : null;
	}

	function setStatus(message, kind = "") {
		if (!statusElement) {
			return;
		}
		statusElement.textContent = message;
		statusElement.classList.toggle("is-error", kind === "error");
		statusElement.classList.toggle("is-loading", kind === "loading");
	}

	function setLoading(loading) {
		const value = loading ? "true" : "false";
		resultList.setAttribute("aria-busy", value);
		content.setAttribute("aria-busy", value);
	}

	function cancelActiveRequest() {
		if (activeController) {
			activeController.abort();
			activeController = null;
		}
		requestId += 1;
		window.clearTimeout(searchTimer);
		searchTimer = 0;
		setLoading(false);
	}

	function startRequest() {
		cancelActiveRequest();
		const controller = new AbortController();
		activeController = controller;
		return { controller, id: requestId };
	}

	function setHeader(result) {
		headerLabel.replaceChildren();
		if (result.headerHTML) {
			headerLabel.innerHTML = result.headerHTML;
			return;
		}
		const strong = document.createElement("strong");
		strong.textContent = (Array.isArray(result.terms) ? result.terms : []).join(
			" | ",
		);
		headerLabel.appendChild(strong);
	}

	function showState(kind, message) {
		content.replaceChildren();
		const state = document.createElement("div");
		state.className = `state state-${kind}`;
		state.textContent = message;
		content.appendChild(state);
		content.scrollTop = 0;
	}

	function showHint() {
		headerLabel.replaceChildren();
		showState("empty", "Enter a word to look up.");
	}

	function clearAll(hint = false) {
		cancelActiveRequest();
		currentResults = [];
		selectedIndex = -1;
		resultList.replaceChildren();
		headerLabel.replaceChildren();
		content.replaceChildren();
		setStatus("");
		if (hint) {
			showHint();
		}
	}

	function renderResultList(results) {
		const list = document.createElement("ul");
		results.forEach((result, index) => {
			const item = document.createElement("li");
			const button = document.createElement("button");
			button.type = "button";
			button.className = "result-list-item";
			button.dataset.index = String(index);

			const terms = document.createElement("strong");
			terms.className = "result-terms";
			terms.textContent = (
				Array.isArray(result.terms) ? result.terms : []
			).join(" | ");

			button.appendChild(terms);
			if (result.dictName) {
				const dictionary = document.createElement("small");
				dictionary.className = "result-dict";
				dictionary.textContent = result.dictName;
				button.appendChild(dictionary);
			}

			item.appendChild(button);
			list.appendChild(item);
		});
		resultList.replaceChildren(list);
	}

	function updateSelectionVisuals() {
		const buttons = resultList.querySelectorAll(".result-list-item");
		buttons.forEach((button, index) => {
			const selected = index === selectedIndex;
			button.classList.toggle("selected", selected);
			if (selected) {
				button.setAttribute("aria-current", "true");
			} else {
				button.removeAttribute("aria-current");
			}
		});
	}

	function selectResult(index, { focus = false } = {}) {
		if (index < 0 || index >= currentResults.length) {
			return;
		}
		selectedIndex = index;
		updateSelectionVisuals();

		const result = currentResults[index];
		setHeader(result);
		const definitions = Array.isArray(result.definitionsHTML)
			? result.definitionsHTML
			: [];
		content.innerHTML = definitions.join("<br/>");
		fixContentLinks();
		content.scrollTop = 0;

		if (focus) {
			const button = resultList.querySelector(
				`.result-list-item[data-index="${index}"]`,
			);
			if (button) {
				button.focus({ preventScroll: true });
				button.scrollIntoView({ block: "nearest" });
			}
		}
	}

	function renderResults(results, query) {
		currentResults = results;
		selectedIndex = -1;
		if (results.length === 0) {
			resultList.replaceChildren();
			headerLabel.replaceChildren();
			showState("empty", `No results for “${query}”.`);
			setStatus("No results");
			return;
		}
		renderResultList(results);
		setStatus(results.length === 1 ? "1 result" : `${results.length} results`);
		selectResult(0);
	}

	function resetActiveAudio() {
		if (activeAudioLink) {
			activeAudioLink.classList.remove("is-playing");
			activeAudioLink = null;
		}
	}

	function ensureAudioPlayer() {
		if (audioPlayer) {
			return audioPlayer;
		}
		audioPlayer = new Audio();
		audioPlayer.preload = "none";
		audioPlayer.addEventListener("ended", () => {
			resetActiveAudio();
			setStatus("");
		});
		audioPlayer.addEventListener("error", () => {
			if (!activeAudioLink) {
				return;
			}
			const ext = activeAudioLink.dataset.audioExt || "audio";
			resetActiveAudio();
			setStatus(`Unable to play ${ext} audio.`, "error");
		});
		return audioPlayer;
	}

	function playAudio(link, ext) {
		const player = ensureAudioPlayer();
		if (activeAudioLink === link && !player.paused) {
			player.pause();
			resetActiveAudio();
			setStatus("");
			return;
		}
		player.pause();
		resetActiveAudio();
		activeAudioLink = link;
		link.classList.add("is-playing");
		player.src = link.href;
		setStatus("Playing audio…");
		const playResult = player.play();
		if (playResult && typeof playResult.catch === "function") {
			playResult.catch((error) => {
				if (error && error.name === "AbortError") {
					return;
				}
				if (activeAudioLink !== link) {
					return;
				}
				resetActiveAudio();
				setStatus(`Unable to play ${ext} audio.`, "error");
			});
		}
	}

	function enhanceAudioLink(link, ext) {
		link.classList.add("audio-link");
		link.dataset.audioExt = ext;
		const label =
			link.getAttribute("aria-label") ||
			link.getAttribute("title") ||
			`Play ${ext.slice(1).toUpperCase()} audio`;
		link.setAttribute("aria-label", label);
		if (!link.getAttribute("title")) {
			link.title = label;
		}
		link.addEventListener("click", (event) => {
			event.preventDefault();
			playAudio(link, ext);
		});
	}

	function markUnsupportedAudioLink(link, ext) {
		link.classList.add("audio-link", "audio-unsupported");
		link.dataset.audioExt = ext;
		const message = `Audio format ${ext} is not supported by this browser`;
		link.title = message;
		link.setAttribute("aria-label", message);
		if (link.querySelector("img") && link.textContent.trim() === "") {
			const fallback = document.createElement("span");
			fallback.className = "audio-fallback";
			fallback.textContent = `Audio (${ext})`;
			link.replaceChildren(fallback);
		}
		link.addEventListener("click", (event) => {
			event.preventDefault();
			setStatus(`Cannot play ${ext} audio in this browser.`, "error");
		});
	}

	function audioExtension(href) {
		let target = href;
		try {
			const url = new URL(href, window.location.href);
			target = url.searchParams.get("path") || url.pathname || "";
		} catch (_) {
			target = href.split(/[?#]/, 1)[0];
		}
		const match = /\.([a-z0-9]+)$/i.exec(target);
		return match ? `.${match[1].toLowerCase()}` : "";
	}

	function hasScheme(href) {
		return /^[a-z][a-z0-9+.-]*:/i.test(href) || href.startsWith("//");
	}

	function wordLinkTerm(href) {
		let term = href;
		const match = /^(?:bword|entry):\/\/(.*)$/i.exec(href);
		if (match) {
			term = match[1];
		}
		const hashIndex = term.indexOf("#");
		if (hashIndex >= 0) {
			term = term.slice(0, hashIndex);
		}
		try {
			term = decodeURIComponent(term);
		} catch (_) {}
		return term;
	}

	function onWordLinkClick(event) {
		event.preventDefault();
		const link = event.currentTarget;
		const href = link.dataset.dictTarget;
		if (!href) {
			return;
		}
		const term = wordLinkTerm(href);
		if (!term) {
			return;
		}
		input.value = term;
		performLookup({
			query: term,
			mode: modeInput.value,
			limit: 1,
			urlMode: "push",
		});
	}

	function fixContentLinks() {
		for (const link of content.querySelectorAll("a[href]")) {
			const href = link.getAttribute("href");
			if (!href || href.startsWith("#")) {
				continue;
			}
			if (href.toLowerCase().startsWith("javascript:")) {
				continue;
			}

			if (/^(?:bword|entry):\/\//i.test(href)) {
				link.dataset.dictTarget = href;
				link.setAttribute("href", "#");
				link.addEventListener("click", onWordLinkClick);
				continue;
			}

			const ext = audioExtension(href);
			if (AUDIO_UNSUPPORTED.has(ext)) {
				markUnsupportedAudioLink(link, ext);
				continue;
			}
			if (AUDIO_PLAYABLE.has(ext)) {
				enhanceAudioLink(link, ext);
				continue;
			}

			if (!hasScheme(href)) {
				link.dataset.dictTarget = href;
				link.setAttribute("href", "#");
				link.addEventListener("click", onWordLinkClick);
			}
		}
	}

	async function fetchQuery(query, mode, limit, signal) {
		const url = new URL("/api/query", window.location.origin);
		url.searchParams.set("query", query);
		url.searchParams.set("mode", mode);
		if (limit > 0) {
			url.searchParams.set("limit", String(limit));
		}
		const response = await fetch(url, { signal, cache: "no-store" });
		let data;
		try {
			data = await response.json();
		} catch (_) {
			throw new Error(`Request failed (${response.status})`);
		}
		if (!response.ok) {
			throw new Error((data && data.error) || `Request failed (${response.status})`);
		}
		if (!Array.isArray(data)) {
			throw new Error((data && data.error) || "Unexpected response");
		}
		return data;
	}

	function updateUrl(query, mode, urlMode) {
		if (!urlMode) {
			return;
		}
		const url = new URL(window.location.href);
		if (query) {
			url.searchParams.set("q", query);
		} else {
			url.searchParams.delete("q");
		}
		url.searchParams.delete("query");
		if (mode && mode !== "fuzzy") {
			url.searchParams.set("mode", mode);
		} else {
			url.searchParams.delete("mode");
		}
		const next = `${url.pathname}${url.search}${url.hash}`;
		const current = `${window.location.pathname}${window.location.search}${window.location.hash}`;
		if (next === current) {
			return;
		}
		if (urlMode === "push") {
			window.history.pushState({ query, mode }, "", next);
		} else {
			window.history.replaceState({ query, mode }, "", next);
		}
	}

	async function performLookup({ query, mode, limit = 0, urlMode = null }) {
		const sanitizedMode = sanitizeMode(mode);
		const { controller, id } = startRequest();
		updateUrl(query, sanitizedMode, urlMode);
		setLoading(true);
		setStatus("Searching…", "loading");

		try {
			const results = await fetchQuery(
				query,
				sanitizedMode,
				limit,
				controller.signal,
			);
			if (id !== requestId) {
				return;
			}
			activeController = null;
			setLoading(false);
			renderResults(results, query);
		} catch (error) {
			if (id !== requestId || (error && error.name === "AbortError")) {
				return;
			}
			activeController = null;
			setLoading(false);
			currentResults = [];
			selectedIndex = -1;
			resultList.replaceChildren();
			headerLabel.replaceChildren();
			showState(
				"error",
				`Lookup failed: ${error && error.message ? error.message : "unknown error"}`,
			);
			setStatus("Lookup failed", "error");
		}
	}

	async function performRandom() {
		const { controller, id } = startRequest();
		setLoading(true);
		setStatus("Loading random entry…", "loading");

		try {
			const response = await fetch("/api/random", {
				signal: controller.signal,
				cache: "no-store",
			});
			let result;
			try {
				result = await response.json();
			} catch (_) {
				throw new Error(`Request failed (${response.status})`);
			}
			if (!response.ok) {
				throw new Error((result && result.error) || `Request failed (${response.status})`);
			}
			if (!result || !Array.isArray(result.terms)) {
				throw new Error((result && result.error) || "Unexpected response");
			}
			if (id !== requestId) {
				return;
			}
			activeController = null;
			setLoading(false);

			const term = result.terms[0] || "";
			input.value = term;
			currentResults = [result];
			selectedIndex = -1;
			renderResultList(currentResults);
			setStatus("1 result");
			selectResult(0);
			updateUrl(term, sanitizeMode(modeInput.value), "push");
		} catch (error) {
			if (id !== requestId || (error && error.name === "AbortError")) {
				return;
			}
			activeController = null;
			setLoading(false);
			currentResults = [];
			selectedIndex = -1;
			resultList.replaceChildren();
			headerLabel.replaceChildren();
			showState(
				"error",
				`Random lookup failed: ${error && error.message ? error.message : "unknown error"}`,
			);
			setStatus("Random lookup failed", "error");
		}
	}

	function restoreFromUrl() {
		const params = new URLSearchParams(window.location.search);
		const query = (params.get("q") || params.get("query") || "").trim();
		const modeParam = params.get("mode");
		const fallbackMode = query ? "fuzzy" : storedMode() || "fuzzy";
		const mode =
			modeParam && MODES.has(modeParam) ? modeParam : fallbackMode;
		modeInput.value = mode;
		input.value = query;
		if (!query) {
			clearAll(true);
			return;
		}
		performLookup({ query, mode, urlMode: null });
	}

	input.addEventListener("keydown", (event) => {
		if (event.key === "Enter") {
			event.preventDefault();
			window.clearTimeout(searchTimer);
			const query = input.value.trim();
			if (!query) {
				clearAll(true);
				updateUrl("", sanitizeMode(modeInput.value), "replace");
				return;
			}
			performLookup({ query, mode: modeInput.value, urlMode: "push" });
			return;
		}
		if (event.key === "ArrowDown" && currentResults.length > 0) {
			event.preventDefault();
			const nextIndex = selectedIndex >= 0 ? selectedIndex : 0;
			selectResult(nextIndex, { focus: true });
		}
	});

	input.addEventListener("input", () => {
		const query = input.value.trim();
		if (!query) {
			clearAll(true);
			updateUrl("", sanitizeMode(modeInput.value), "replace");
			return;
		}
		if (!config.searchOnType) {
			return;
		}
		if (modeInput.value === "regex" && !config.searchOnTypeOnRegex) {
			return;
		}
		if (query.length < config.searchOnTypeMinLength) {
			cancelActiveRequest();
			currentResults = [];
			selectedIndex = -1;
			resultList.replaceChildren();
			headerLabel.replaceChildren();
			content.replaceChildren();
			setStatus(
				`Type at least ${config.searchOnTypeMinLength} characters.`,
			);
			updateUrl("", sanitizeMode(modeInput.value), "replace");
			return;
		}
		cancelActiveRequest();
		searchTimer = window.setTimeout(() => {
			performLookup({
				query: input.value.trim(),
				mode: modeInput.value,
				urlMode: "replace",
			});
		}, 250);
	});

	modeInput.addEventListener("change", () => {
		const mode = sanitizeMode(modeInput.value);
		modeInput.value = mode;
		writeStorage(MODE_STORAGE_KEY, mode);
		cancelActiveRequest();
		const query = input.value.trim();
		if (!query) {
			updateUrl("", mode, "push");
			return;
		}
		performLookup({ query, mode, urlMode: "push" });
	});

	randomButton.addEventListener("click", () => {
		performRandom();
	});

	resultList.addEventListener("click", (event) => {
		const button = event.target.closest
			? event.target.closest(".result-list-item")
			: null;
		if (!button || !resultList.contains(button)) {
			return;
		}
		selectResult(Number(button.dataset.index));
	});

	resultList.addEventListener("keydown", (event) => {
		const button = event.target.closest
			? event.target.closest(".result-list-item")
			: null;
		if (!button) {
			return;
		}
		const current = Number(button.dataset.index);
		const count = currentResults.length;
		if (!Number.isInteger(current) || current < 0 || current >= count) {
			return;
		}
		let next = null;
		if (event.key === "ArrowDown") {
			next = Math.min(count - 1, current + 1);
		} else if (event.key === "ArrowUp") {
			if (current === 0) {
				event.preventDefault();
				input.focus();
				return;
			}
			next = current - 1;
		} else if (event.key === "Home") {
			next = 0;
		} else if (event.key === "End") {
			next = count - 1;
		} else {
			return;
		}
		event.preventDefault();
		selectResult(next, { focus: true });
	});

	document.addEventListener("keydown", (event) => {
		if (event.defaultPrevented) {
			return;
		}
		const target = event.target;
		const isEditable =
			target instanceof HTMLElement &&
			(target.tagName === "INPUT" ||
				target.tagName === "TEXTAREA" ||
				target.tagName === "SELECT" ||
				target.isContentEditable);

		if (
			event.key === "/" &&
			!isEditable &&
			!event.ctrlKey &&
			!event.metaKey &&
			!event.altKey
		) {
			event.preventDefault();
			input.focus();
			input.select();
			return;
		}

		if (event.key !== "Escape" || target === modeInput) {
			return;
		}
		const inResult =
			target instanceof Element &&
			target.closest(".result-list-item") !== null;
		if (target !== input && !inResult && target !== document.body) {
			return;
		}
		window.clearTimeout(searchTimer);
		if (input.value) {
			input.value = "";
			clearAll(true);
			updateUrl("", sanitizeMode(modeInput.value), "replace");
		}
		if (target !== input) {
			input.focus();
		}
	});

	themeToggle.addEventListener("click", () => {
		const next = resolvedTheme() === "dark" ? "light" : "dark";
		document.documentElement.dataset.theme = next;
		writeStorage(THEME_STORAGE_KEY, next);
		updateThemeButton();
	});

	if (typeof themeQuery.addEventListener === "function") {
		themeQuery.addEventListener("change", () => {
			if (!storedTheme()) {
				updateThemeButton();
			}
		});
	}

	window.addEventListener("popstate", restoreFromUrl);

	function init() {
		syncThemeFromStorage();
		const params = new URLSearchParams(window.location.search);
		const query = (params.get("q") || params.get("query") || "").trim();
		const modeParam = params.get("mode");
		const fallbackMode = query ? "fuzzy" : storedMode() || "fuzzy";
		modeInput.value =
			modeParam && MODES.has(modeParam) ? modeParam : fallbackMode;
		if (query) {
			input.value = query;
			performLookup({ query, mode: modeInput.value, urlMode: null });
		} else {
			showHint();
		}
	}

	init();
})();
