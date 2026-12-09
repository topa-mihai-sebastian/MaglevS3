FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/rebalancer ./cmd/rebalancer

FROM alpine:3.21
COPY --from=build /out/rebalancer /usr/local/bin/rebalancer
ENTRYPOINT ["rebalancer"]
