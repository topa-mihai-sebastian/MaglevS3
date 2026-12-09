FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/storagenode ./cmd/storagenode

FROM alpine:3.21
COPY --from=build /out/storagenode /usr/local/bin/storagenode
EXPOSE 9000
ENTRYPOINT ["storagenode"]
ENV DATA_DIR=/data
