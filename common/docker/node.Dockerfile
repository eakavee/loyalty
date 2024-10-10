FROM oven/bun:1.1.4 AS deps
ARG PACKAGE
ARG CATEGORY=apps
ARG DIRECTORY=${CATEGORY}/${PACKAGE}
ARG GITHUB_TOKEN

WORKDIR /work
COPY ./${DIRECTORY}/package.json bun.lockb bunfig.toml ./

RUN bun install --no-save

FROM node:20-alpine AS builder
ARG PACKAGE
ARG CATEGORY=apps
ARG DIRECTORY=${CATEGORY}/${PACKAGE}

ENV NODE_ENV production

WORKDIR /work

COPY ./${DIRECTORY}/ .
# copy install node_modules
COPY --from=deps /work/node_modules ./node_modules

RUN npm run build

# Production image, copy all the files and run remix
FROM node:20-alpine AS runner
ARG PORT=3000

WORKDIR /app

ENV NODE_ENV production
ENV PORT ${PORT}

RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 remix

COPY --from=builder /work ./

USER remix
EXPOSE ${PORT}

CMD ["npm", "start"]
