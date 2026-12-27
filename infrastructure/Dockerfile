# syntax=docker/dockerfile:1

FROM golang:1.27 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./cmd/http \
 && CGO_ENABLED=0 go build -trimpath -o /out/migrate ./cmd/migration

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
COPY --from=build /out/migrate /migrate

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/server"]
