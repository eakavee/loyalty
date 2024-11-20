# use the official Bun image
# see all versions at https://hub.docker.com/r/oven/bun/tags
FROM oven/bun:1 AS base
WORKDIR /usr/src/app

# install dependencies into temp directory
# this will cache them and speed up future builds
FROM base AS install
ARG PACKAGE
ARG CATEGORY=apps
ARG DIRECTORY=${CATEGORY}/${PACKAGE}
ARG GITHUB_TOKEN
WORKDIR /temp/dev
RUN echo "{\"workspaces\": [\"${DIRECTORY}\", \"packages/*\"]}" > ./package.json
COPY bun.lockb bunfig.toml ./
COPY ${DIRECTORY}/package.json ./${DIRECTORY}/
COPY packages .
RUN bun install --no-save

# copy node_modules from temp directory
# then copy all (non-ignored) project files into the image
FROM node:20-alpine as runner
ARG PACKAGE
ARG CATEGORY=apps
ARG DIRECTORY=${CATEGORY}/${PACKAGE}
WORKDIR /usr/src/app

COPY --from=install /temp/dev ./
COPY ./${DIRECTORY} ./${DIRECTORY}
WORKDIR /usr/src/app/${DIRECTORY}

# run the app
EXPOSE 3000
ENTRYPOINT ["npm", "run", "dev", "--", "--port", "3000"]
