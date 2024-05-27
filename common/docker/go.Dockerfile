FROM golang:1.21-alpine as builder
ARG PACKAGE
ARG CATEGORY=apps
ARG DIRECTORY=${CATEGORY}/${PACKAGE}

RUN apk add --no-cache make

WORKDIR /work/${DIRECTORY}

COPY ./${DIRECTORY}/go.mod ./go.mod
COPY ./${DIRECTORY}/go.sum ./go.sum
RUN go mod download

WORKDIR /work
COPY ./${DIRECTORY} ./${DIRECTORY}
COPY ./packages ./packages

RUN go work init
RUN go work use packages/*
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
