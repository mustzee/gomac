#!/bin/bash
# Install GoMac Menu Bar Plugin
# Works with SwiftBar or BitBar

set -e

echo "GoMac Menu Bar Plugin Installer"
echo "================================"
echo ""

# Check for SwiftBar or BitBar
PLUGIN_DIR=""

if [ -d "$HOME/Library/Application Support/SwiftBar" ]; then
    PLUGIN_DIR="$HOME/Library/Application Support/SwiftBar"
    echo "✓ Found SwiftBar"
elif [ -d "$HOME/Library/Application Support/BitBar" ]; then
    PLUGIN_DIR="$HOME/Library/Application Support/BitBar"
    echo "✓ Found BitBar"
else
    echo "⚠ SwiftBar or BitBar not found!"
    echo ""
    echo "To use menu bar integration, please install SwiftBar:"
    echo "  brew install swiftbar"
    echo ""
    echo "Or install BitBar:"
    echo "  brew install bitbar"
    echo ""
    read -p "Would you like to install SwiftBar now? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "Installing SwiftBar..."
        brew install swiftbar
        PLUGIN_DIR="$HOME/Library/Application Support/SwiftBar"
    else
        echo "Skipping menu bar installation."
        exit 0
    fi
fi

# Create plugin directory if it doesn't exist
mkdir -p "$PLUGIN_DIR"

# Create the plugin script
PLUGIN_FILE="$PLUGIN_DIR/gomac.5m.sh"

cat > "$PLUGIN_FILE" <<'EOF'
#!/bin/bash
# <bitbar.title>GoMac</bitbar.title>
# <bitbar.version>v1.0</bitbar.version>
# <bitbar.author>GoMac</bitbar.author>
# <bitbar.author.github>mustzee</bitbar.author.github>
# <bitbar.desc>Mac M2 productivity automation tool</bitbar.desc>
# <bitbar.dependencies>gomac</bitbar.dependencies>

# Check if gomac is installed
if ! command -v gomac &> /dev/null; then
    echo "⚠️ GoMac"
    echo "---"
    echo "GoMac not installed"
    exit 0
fi

# Display menu bar icon and title
echo "🚀 GoMac"
echo "---"

# Get quick stats
UNREAD_COUNT=$(gomac google gmail list --query "is:unread" --max 1 2>/dev/null | grep -c "From:" || echo "0")
TODAY_EVENTS=$(gomac google calendar list --max 10 2>/dev/null | grep -c "^  -" || echo "0")

echo "📧 Unread: $UNREAD_COUNT | 📅 Events: $TODAY_EVENTS"
echo "---"

# Automation commands
echo "⚡ Automation"
echo "--Daily Briefing | bash='gomac auto daily-briefing' terminal=true refresh=true"
echo "--Email Digest (24h) | bash='gomac auto email-digest --hours 24' terminal=true refresh=true"
echo "--Smart Schedule | bash='gomac auto smart-schedule --task \"Meeting\" --duration 30' terminal=true"

echo "---"

# Google services
echo "📱 Google Services"
echo "--📅 Calendar | bash='gomac google calendar list' terminal=true"
echo "--📧 Gmail | bash='gomac google gmail list' terminal=true"
echo "--📁 Drive | bash='gomac google drive list' terminal=true"

echo "---"

# AI commands
echo "🤖 AI Assistant"
echo "--Summarize Clipboard | bash='pbpaste | gomac ai summarize --input -' terminal=true"
echo "--Generate Ideas | bash='gomac ai generate --prompt \"Give me 5 productivity tips\"' terminal=true"

echo "---"

# Configuration
echo "⚙️ Settings"
echo "--Configuration | bash='gomac config show' terminal=true"
echo "--Refresh | refresh=true"

echo "---"
echo "Open GoMac Directory | bash='open ~/.gomac' terminal=false"
EOF

chmod +x "$PLUGIN_FILE"

echo ""
echo "✓ Menu bar plugin installed!"
echo "  Location: $PLUGIN_FILE"
echo ""
echo "The plugin will refresh every 5 minutes."
echo "Click on the GoMac icon in your menu bar to see your productivity tools!"
echo ""
echo "Note: You may need to restart SwiftBar/BitBar or click 'Refresh All' to see the plugin."
