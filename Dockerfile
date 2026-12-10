FROM golang:1.27-trixie AS builder

WORKDIR /src/todox

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Copy everything in assets to the public folder
RUN cp internal/assets/* public/

# Building the migrate command
RUN CGO_ENABLED=1 go build -tags osusergo,netgo -buildvcs=false -o bin/migrate ./cmd/migrate

# Building the app
RUN CGO_ENABLED=1 go build -tags osusergo,netgo -buildvcs=false -o bin/app ./cmd/app

FROM debian:trixie-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Copying binaries
COPY --from=builder /src/todox/bin/migrate /usr/local/bin/migrate
COPY --from=builder /src/todox/bin/app /usr/local/bin/app

CMD ["/bin/sh", "-c", "migrate && exec app"]
