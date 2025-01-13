#!/bin/sh

# Perform any necessary initialization steps here

# Set the default log level to info if not provided
LOG_LEVEL=${LOG_LEVEL:-info}

# Check if DEBUG environment variable is set to true
if [ "$DEBUG" = "true" ]; then
  LOG_LEVEL=debug
fi

echo $LOG_LEVEL

# Start Gunicorn with the appropriate log level
exec gunicorn -w 4 -b 0.0.0.0:5000 app:gunicorn_app --timeout 60 --log-level $LOG_LEVEL
