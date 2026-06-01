FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /redfish-server .

FROM scratch
COPY --from=builder /redfish-server /redfish-server
COPY etc/config.yaml /etc/config.yaml
EXPOSE 8443
ENTRYPOINT ["/redfish-server", "serve", "-c", "/etc/config.yaml"]
