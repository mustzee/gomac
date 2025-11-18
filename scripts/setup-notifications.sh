#!/bin/bash
# Setup macOS notifications for GoMac
# Optionally installs terminal-notifier for rich notifications

set -e

echo "GoMac Notification Setup"
echo "========================"
echo ""

# Check if terminal-notifier is installed
if command -v terminal-notifier &> /dev/null; then
    echo "✓ terminal-notifier is already installed"
else
    echo "terminal-notifier provides richer notifications with more options."
    echo ""
    read -p "Would you like to install terminal-notifier? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "Installing terminal-notifier..."
        if command -v brew &> /dev/null; then
            brew install terminal-notifier
            echo "✓ terminal-notifier installed successfully!"
        else
            echo "⚠ Homebrew not found. Please install Homebrew first:"
            echo "  /bin/bash -c \"\$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)\""
            exit 1
        fi
    else
        echo "Skipping terminal-notifier installation."
        echo "GoMac will use system notifications (osascript)."
    fi
fi

echo ""
echo "Testing notification..."
osascript -e 'display notification "GoMac notification system is working!" with title "GoMac" sound name "Ping"'

echo ""
echo "✓ Notification setup complete!"
echo ""
echo "You can now receive notifications from GoMac automation tasks."
