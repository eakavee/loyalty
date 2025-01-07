FROM golang:1.22-alpine as builder
ARG PACKAGE
ARG CATEGORY=apps
ARG DIRECTORY=${CATEGORY}/${PACKAGE}
ARG GITHUB_TOKEN

RUN apk add --no-cache make git

WORKDIR /work/${DIRECTORY}

RUN echo "machine github.com login oolio-bot password ${GITHUB_TOKEN}" > ~/.netrc
RUN export GOPRIVATE=github.com/oolio-group/pkg

COPY ./${DIRECTORY}/go.mod ./go.mod
COPY ./${DIRECTORY}/go.sum ./go.sum
COPY ./packages/eventstreaming ./packages/eventstreaming
RUN go work init
RUN go work use .
RUN go work use ./packages/eventstreaming
RUN go mod download

WORKDIR /work
COPY ./${DIRECTORY} ./${DIRECTORY}

RUN go work init
RUN go work use ${DIRECTORY}

RUN make -C ${DIRECTORY}
RUN mv ./${DIRECTORY}/dist /work/dist

FROM alpine:3.15
ARG PORT=5000

RUN apk add --no-cache tzdata

RUN addgroup -S oolio; \
  adduser -S oolio -G oolio -D  -h /home/oolio -s /bin/nologin; \
  chown -R oolio:oolio /home/oolio

WORKDIR /app
COPY --from=builder /work/dist ./

ENV PORT ${PORT}
EXPOSE ${PORT}

USER oolio

ENTRYPOINT ["/app/bin"]
