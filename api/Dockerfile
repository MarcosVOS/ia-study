# The application image (ADR-0020): api, worker and migrate in one image. The
# executable is chosen by the command, e.g. `docker run <image> worker`.

FROM golang:1.27.4-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/ ./cmd/api ./cmd/worker ./cmd/migrate

FROM debian:trixie-slim
# curl serves the Compose health checks; poppler-utils is the worker's
# pdftotext, which extracts the text of each PDF page (ADR-0023).
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates curl poppler-utils \
	&& rm -rf /var/lib/apt/lists/*
COPY --from=build /out/ /usr/local/bin/
USER 10001
CMD ["api"]
