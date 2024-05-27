FROM node:20-alpine AS deps
ARG PACKAGE
ARG CATEGORY=apps
ARG DIRECTORY=${CATEGORY}/${PACKAGE}
ARG GITHUB_TOKEN
ARG INFRAGISTICS_TOKEN

RUN apk add --no-cache python3 make g++

WORKDIR /work
COPY ./${DIRECTORY}/package.json yarn.lock ./

RUN yarn set version 3.6.1
RUN yarn config set nodeLinker "node-modules"
RUN yarn config set npmScopes.hitz-group.npmRegistryServer "https://npm.pkg.github.com"
RUN yarn config set npmScopes.hitz-group.npmAuthToken ${GITHUB_TOKEN}
RUN yarn config set npmScopes.oolio-group.npmRegistryServer "https://npm.pkg.github.com"
RUN yarn config set npmScopes.oolio-group.npmAuthToken ${GITHUB_TOKEN}
RUN yarn config set npmScopes.infragistics.npmRegistryServer "https://packages.infragistics.com/npm/js-licensed/"
RUN yarn config set npmScopes.infragistics.npmAuthIdent ${INFRAGISTICS_TOKEN}
RUN yarn workspace @oolio/${PACKAGE} install

FROM node:20-alpine AS builder
ARG PACKAGE
ARG CATEGORY=apps
ARG DIRECTORY=${CATEGORY}/${PACKAGE}

ENV NODE_ENV production

WORKDIR /work

COPY ./${DIRECTORY}/ .
# copy install node_modules
COPY --from=deps /work/node_modules ./node_modules

RUN yarn build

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
