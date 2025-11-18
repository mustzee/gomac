#!/bin/bash
# Daily briefing automation script for macOS
# Optimized for Mac M2 Silicon

set -e

GOMAC_BIN="${GOMAC_BIN:-gomac}"
LOG_DIR="${HOME}/.gomac/logs"
LOG_FILE="${LOG_DIR}/daily-briefing-$(date +%Y%m%d).log"

# Create log directory
mkdir -p "$LOG_DIR"

echo "Running daily briefing at $(date)" | tee -a "$LOG_FILE"

# Run daily briefing
"$GOMAC_BIN" auto daily-briefing | tee -a "$LOG_FILE"

# Optional: Send notification using macOS notification system
osascript -e 'display notification "Daily briefing is ready!" with title "GoMac"'

echo "Daily briefing completed at $(date)" >> "$LOG_FILE"
