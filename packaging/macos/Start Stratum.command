#!/usr/bin/env bash
cd "$(dirname "$0")"
nohup ./stratum >/dev/null 2>&1 </dev/null &
osascript -e 'tell application "Terminal" to close front window' >/dev/null 2>&1 &
