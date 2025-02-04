#!/bin/sh
set -e

# Set the default log level to info if not provided
LOG_LEVEL=${LOG_LEVEL:-info}

# Check if DEBUG environment variable is set to true
if [ "$DEBUG" = "true" ]; then
  LOG_LEVEL=debug
fi

# Function to log messages with timestamp
log() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $1"
}

# Function to run the web service
run_web_service() {
    log "Starting feedback web service..."
    if [ -n "$PORT" ]; then
        log "Using custom port: $PORT"
    else
        export PORT=5000
        log "Using default port: $PORT"
    fi

    if [ "$DEBUG" = "true" ]; then
        log "Running in DEBUG mode"
        exec python app.py serve --debug
    else
        log "Running in PRODUCTION mode"
        exec gunicorn -w 4 -b 0.0.0.0:$PORT "app:create_app()" --timeout 60 --log-level $LOG_LEVEL
    fi
}

# Function to run pending tasks check
run_pending_task_checker() {
    log "Starting pending tasks check..."
    exec python app.py check-pending-tasks
}

# Main logic to handle different commands
case "${1:-service}" in
    "check-pending-tasks")
        run_pending_task_checker
        ;;
    *)
        # Default to running web service for any other or no command
        run_web_service
        ;;
esac
