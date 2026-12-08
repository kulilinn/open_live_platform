FROM golang:1.24 AS build

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/open-live-platform ./cmd/platform

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/open-live-platform /open-live-platform
EXPOSE 8080
ENTRYPOINT ["/open-live-platform"]

