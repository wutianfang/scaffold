"""Send one Scaffold workout operation via curl, without automatic retries."""

import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys

READS = ("list_workout_categories", "list_workouts", "get_workout",
         "list_exercises", "get_exercise_history")
WRITES = ("create_workout", "append_exercise", "append_sets",
          "update_workout", "update_exercise")


def base_url():
    url = os.getenv("SCAFFOLD_URL")
    if not url:
        config = Path.home() / ".scaffold" / "url"
        if not config.is_file():
            raise ValueError("Set SCAFFOLD_URL or create ~/.scaffold/url")
        url = config.read_text(encoding="utf-8-sig")
    url = url.strip().rstrip("/")
    if not re.fullmatch(r"https?://(?:[a-zA-Z0-9._-]+|\[[0-9a-fA-F:]+\])(?::[0-9]{1,5})?", url):
        raise ValueError("Expected a base URL like http://host:8080 without a path")
    return url


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tool", choices=("doctor",) + READS + WRITES,
                        help="doctor checks connectivity with list_workout_categories")
    inputs = parser.add_mutually_exclusive_group()
    inputs.add_argument("--json", default="{}", help="JSON object, default {}")
    inputs.add_argument("--file", help="UTF-8 JSON file, or - for stdin")
    args = parser.parse_args()
    tool = "list_workout_categories" if args.tool == "doctor" else args.tool
    raw = args.json
    if args.file:
        data = sys.stdin.buffer.read() if args.file == "-" else Path(args.file).read_bytes()
        raw = data.decode("utf-8-sig")
    params = json.loads(raw)
    if not isinstance(params, dict):
        parser.error("Expected a JSON object")
    if tool in WRITES:
        key = params.get("request_id")
        if not isinstance(key, str) or not key.strip():
            parser.error("Provide a unique request_id and keep it for retries")

    # Never load a user curlrc, follow redirects or send private data to a proxy.
    result = subprocess.run([
        "curl", "-q", "-sS", "--noproxy", "*", "--connect-timeout", "5",
        "--max-time", "30", "-H", "Content-Type: application/json",
        "--data-binary", "@-", "-w", "\n%{http_code}",
        f"{base_url()}/api/agent/{tool}",
    ], input=raw.encode("utf-8"), stdout=subprocess.PIPE)
    if result.returncode:
        raise ValueError(f"curl failed ({result.returncode}). For writes retry only with identical parameters and request_id")
    body, _, code = result.stdout.rpartition(b"\n")
    if not code.startswith(b"2"):
        sys.stderr.buffer.write(b"HTTP " + code + b" " + body.strip() + b"\n")
        return 1
    if not isinstance(json.loads(body), dict):
        raise ValueError("Expected a JSON object from Scaffold")
    sys.stdout.buffer.write(body.strip() + b"\n")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, ValueError) as exc:
        sys.exit(str(exc))
