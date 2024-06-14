FROM node:20-alpine
ARG GITHUB_TOKEN

RUN apk update && apk add --no-cache libc6-compat git

RUN npm set @oolio-group:registry=https://npm.pkg.github.com
RUN npm set //npm.pkg.github.com/:_authToken=${GITHUB_TOKEN}

WORKDIR /work

ENV NODE_ENV production
ENV PORT ${PORT}

EXPOSE ${PORT}
