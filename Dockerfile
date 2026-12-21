FROM --platform=$BUILDPLATFORM golang:1.26 AS source
WORKDIR /code
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM source AS test
RUN go test ./...

FROM source AS builder
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/main .

FROM scratch
COPY --from=builder /out/main /server/main
WORKDIR /server
CMD ["./main"]
