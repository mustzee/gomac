#!/bin/bash
# Install LaunchAgent for automated tasks on macOS
# Optimized for Mac M2 Silicon

set -e

LAUNCH_AGENTS_DIR="${HOME}/Library/LaunchAgents"
PLIST_FILE="${LAUNCH_AGENTS_DIR}/com.mustzee.gomac.daily.plist"
GOMAC_BIN="$(which gomac || echo '/usr/local/bin/gomac')"

echo "Installing GoMac LaunchAgent..."

# Create LaunchAgents directory if it doesn't exist
mkdir -p "$LAUNCH_AGENTS_DIR"

# Create plist file for daily briefing
cat > "$PLIST_FILE" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.mustzee.gomac.daily</string>
    <key>ProgramArguments</key>
    <array>
        <string>${GOMAC_BIN}</string>
        <string>auto</string>
        <string>daily-briefing</string>
    </array>
    <key>StartCalendarInterval</key>
    <dict>
        <key>Hour</key>
        <integer>8</integer>
        <key>Minute</key>
        <integer>0</integer>
    </dict>
    <key>StandardOutPath</key>
    <string>${HOME}/.gomac/logs/daily-briefing.log</string>
    <key>StandardErrorPath</key>
    <string>${HOME}/.gomac/logs/daily-briefing-error.log</string>
</dict>
</plist>
EOF

# Load the LaunchAgent
launchctl unload "$PLIST_FILE" 2>/dev/null || true
launchctl load "$PLIST_FILE"

echo "✓ LaunchAgent installed successfully!"
echo "  Daily briefing will run every day at 8:00 AM"
echo "  Plist file: $PLIST_FILE"
echo ""
echo "To disable: launchctl unload $PLIST_FILE"
echo "To enable:  launchctl load $PLIST_FILE"
