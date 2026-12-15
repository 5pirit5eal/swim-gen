### Build the BFF binary
FROM golang:1.27@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . ./

# CGO_ENABLED=0 disables cgo, which allows to build a static binary.
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -trimpath -ldflags="-s -w" -o service .

# static-debian12 is a distroless image including ca-certificates. The BFF calls
# Google APIs over TLS, so the CA bundle is required.
FROM gcr.io/distroless/static-debian12@sha256:6447365a6337c3732f412d1b74357b30a633831955b2bc45552b0086be907687

COPY --from=builder /build/service /bin/bff

USER nonroot:nonroot

EXPOSE 8080

CMD ["/bin/bff"]
