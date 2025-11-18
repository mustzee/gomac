#!/bin/bash
# Email digest automation script for macOS
# Optimized for Mac M2 Silicon

set -e

GOMAC_BIN="${GOMAC_BIN:-gomac}"
LOG_DIR="${HOME}/.gomac/logs"
LOG_FILE="${LOG_DIR}/email-digest-$(date +%Y%m%d).log"
HOURS="${1:-24}"

# Create log directory
mkdir -p "$LOG_DIR"

echo "Creating email digest for last $HOURS hours at $(date)" | tee -a "$LOG_FILE"

# Run email digest
"$GOMAC_BIN" auto email-digest --hours "$HOURS" | tee -a "$LOG_FILE"

# Optional: Send notification
osascript -e "display notification \"Email digest for last $HOURS hours is ready!\" with title \"GoMac\""

echo "Email digest completed at $(date)" >> "$LOG_FILE"
