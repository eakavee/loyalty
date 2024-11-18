FROM openpolicyagent/opa:0.67.0-static
ARG PACKAGE
ARG CATEGORY=apps
ARG DIRECTORY=${CATEGORY}/${PACKAGE}
COPY ./${DIRECTORY}/ /policies
CMD ["run", "--ignore=.*", "--server", "/policies"]
