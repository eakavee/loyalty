# Stage 1: Install dependencies
FROM python:3.13.0-slim

# Define build arguments
ARG PACKAGE
ARG CATEGORY=apps
ARG APP_DIR=${CATEGORY}/${PACKAGE}

WORKDIR /app

# Copy the requirements.toml and any other necessary files
COPY ./${APP_DIR}/requirements.txt ./

# Install Rye and markupsafe
RUN pip install uv

# Install dependencies using uv
RUN uv pip install --no-cache --system -r requirements.txt

# Create non-root user using Debian commands
RUN groupadd -r oolio && \
    useradd -r -g oolio -d /home/oolio -s /sbin/nologin -M oolio && \
    mkdir -p /home/oolio && \
    chown -R oolio:oolio /home/oolio

# Copy the rest of the application code
COPY ./${APP_DIR} ./

# Expose the port that the Flask app runs on (change if necessary)
EXPOSE 5000

USER oolio

# Specify the command to run your application
ENTRYPOINT ["./entrypoint.sh"]
