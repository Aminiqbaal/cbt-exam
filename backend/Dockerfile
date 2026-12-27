
FROM golang:1 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

ENV PORT=8080

EXPOSE 8080

COPY --from=build /api /api

ENTRYPOINT ["/api"]
