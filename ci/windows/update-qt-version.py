#!/usr/bin/env python3

from __future__ import annotations

import argparse
import re
import shutil
import subprocess
import sys
import tempfile
import time
from functools import partial
from pathlib import Path
from urllib.request import urlopen

REPO_URL = "https://repo.msys2.org/mingw/ucrt64"
DB_URL = f"{REPO_URL}/ucrt64.db.tar.zst"
PACKAGE_NAME = "mingw-w64-ucrt-x86_64-qt6-static"
WORKFLOW_PATH = (
	Path(__file__).resolve().parents[2] / ".github/workflows/build-windows.yml"
)


def parse_desc(text: str) -> dict[str, str]:
	fields: dict[str, list[str]] = {}
	current: str | None = None
	for line in text.splitlines():
		if line.startswith("%") and line.endswith("%"):
			current = line[1:-1]
			fields[current] = []
		elif line and current is not None:
			fields[current].append(line)
	return {key: "\n".join(lines).strip() for key, lines in fields.items()}


def find_package_desc(db_path: Path, package_name: str) -> str:
	listing = subprocess.run(
		["tar", "--zstd", "-tf", str(db_path)],
		check=True,
		capture_output=True,
		text=True,
	).stdout
	entries = [
		entry
		for entry in listing.splitlines()
		if entry.startswith(f"{package_name}-") and entry.endswith("/desc")
	]
	if len(entries) != 1:
		raise RuntimeError(
			f"Expected one package entry for {package_name}, found {len(entries)}"
		)
	return subprocess.run(
		["tar", "--zstd", "-xOf", str(db_path), entries[0]],
		check=True,
		capture_output=True,
		text=True,
	).stdout


def download_package_db(destination: Path) -> None:
	last_error: OSError | None = None
	for attempt in range(1, 4):
		try:
			with (
				urlopen(DB_URL, timeout=30) as response,
				destination.open("wb") as output,
			):
				shutil.copyfileobj(response, output)
		except OSError as error:
			last_error = error
			if attempt < 3:
				time.sleep(2 * attempt)
		else:
			return
	raise RuntimeError(f"Failed to download {DB_URL}") from last_error


def fetch_latest_package() -> dict[str, str]:
	with tempfile.TemporaryDirectory() as temp_dir:
		db_path = Path(temp_dir) / "ucrt64.db.tar.zst"
		download_package_db(db_path)
		desc = find_package_desc(db_path, PACKAGE_NAME)
	fields = parse_desc(desc)
	for key in ("VERSION", "FILENAME", "SHA256SUM"):
		if not fields.get(key):
			raise RuntimeError(f"Missing {key} in {PACKAGE_NAME} package metadata")
	return fields


def format_env_value(match: re.Match[str], value: str) -> str:
	old_value = match.group(2)
	formatted = f'"{value}"' if old_value.startswith('"') else value
	return f"{match.group(1)}{formatted}{match.group(3)}"


def update_workflow(workflow_path: Path, values: dict[str, str]) -> bool:
	content = workflow_path.read_text(encoding="utf-8")
	updated = content
	for key, value in values.items():
		pattern = re.compile(rf"(?m)^([ \t]*{re.escape(key)}:[ \t]*)(.*?)([ \t]*)$")
		updated, count = pattern.subn(
			partial(format_env_value, value=value), updated, count=1
		)
		if count != 1:
			raise RuntimeError(f"Could not find {key} in {workflow_path}")
	if updated == content:
		return False
	workflow_path.write_text(updated, encoding="utf-8")
	return True


def main() -> None:
	parser = argparse.ArgumentParser(
		description=(
			"Update build-windows.yml to the latest MSYS2 UCRT64 static Qt package"
		)
	)
	parser.add_argument(
		"--workflow",
		type=Path,
		default=WORKFLOW_PATH,
		help="path to build-windows.yml",
	)
	parser.add_argument(
		"--dry-run",
		action="store_true",
		help="show the new values without writing the workflow",
	)
	args = parser.parse_args()

	package = fetch_latest_package()
	version_release = package["VERSION"]
	qt_version, separator, package_release = version_release.rpartition("-")
	if not separator or not qt_version or not package_release:
		raise RuntimeError(f"Unexpected Qt package version: {version_release}")
	filename = package["FILENAME"]
	values = {
		"QT_VERSION": qt_version,
		"QT_PACKAGE_RELEASE": package_release,
		"QT_PACKAGE_FILE": filename,
		"QT_PACKAGE_SHA256": package["SHA256SUM"],
		"QT_PACKAGE_URL": f"{REPO_URL}/{filename}",
	}
	if args.dry_run:
		for key, value in values.items():
			sys.stdout.write(f"{key}={value}\n")
		return
	changed = update_workflow(args.workflow, values)
	status = "Updated" if changed else "Already up to date"
	sys.stdout.write(f"{status}: {args.workflow} (Qt {qt_version}-{package_release})\n")


if __name__ == "__main__":
	main()
