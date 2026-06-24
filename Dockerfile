# This is a multi-stage Dockerfile and requires >= Docker 17.05
# https://docs.docker.com/engine/userguide/eng-image/multistage-build/
FROM golang:1.25-bookworm AS builder

ENV GOPROXY=https://proxy.golang.org
ENV PATH="${PATH}:/root/go/bin"

# Node 20+ is required for Yarn 4 (see packageManager in package.json).
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl git \
    && curl -fsSL https://deb.nodesource.com/setup_20.x | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && rm -rf /var/lib/apt/lists/*

RUN go install github.com/gobuffalo/cli/cmd/buffalo@latest

WORKDIR /src/go_buffalo_guestbook

# Cache frontend deps unless package.json or yarn config changes.
ADD package.json .
ADD yarn.lock .yarnrc.yml ./
RUN mkdir .yarn
COPY .yarn .yarn
RUN corepack enable && yarn install

COPY go.mod go.sum ./
RUN go mod download

ADD . .
RUN buffalo build --static -o /bin/app

FROM alpine:3.21

RUN apk add --no-cache bash ca-certificates wget

WORKDIR /bin/

COPY --from=builder /bin/app .

ENV GO_ENV=production
ENV ADDR=0.0.0.0

EXPOSE 3000

CMD /bin/app migrate && exec /bin/app
