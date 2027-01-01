#!/usr/bin/env python3

from __future__ import annotations

import tomllib
from dataclasses import dataclass
from pathlib import Path

WINDOWS_CI_DIR = Path(__file__).resolve().parent
WINDOWS_CONFIG_FILE = WINDOWS_CI_DIR / "config.toml"


@dataclass(frozen=True)
class WindowsConfig:
	qt_version: str
	qt_package_release: str
	qt_package_file: str
	qt_package_sha256: str
	qt_package_url: str
	go_version: str

	@property
	def qt_cache_key(self) -> str:
		return (
			f"qt-static-Windows-{self.qt_version}-{self.qt_package_release}"
			f"-{self.qt_package_sha256}"
		)


def _required_string(values: dict[str, object], key: str) -> str:
	value = values.get(key)
	if not isinstance(value, str) or not value:
		raise ValueError(
			f"'{key}' must be a non-empty string in {WINDOWS_CONFIG_FILE}"
		)
	return value


def load_config() -> WindowsConfig:
	with WINDOWS_CONFIG_FILE.open("rb") as config_file:
		values = tomllib.load(config_file)

	return WindowsConfig(
		qt_version=_required_string(values, "qt_version"),
		qt_package_release=_required_string(values, "qt_package_release"),
		qt_package_file=_required_string(values, "qt_package_file"),
		qt_package_sha256=_required_string(values, "qt_package_sha256"),
		qt_package_url=_required_string(values, "qt_package_url"),
		go_version=_required_string(values, "go_version"),
	)
