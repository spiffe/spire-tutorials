FROM golang:1.24 AS build-stage

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o fezzibank-webapp .

FROM gcr.io/distroless/static-debian12:nonroot AS production-stage
COPY --from=build-stage /app/fezzibank-webapp /opt/fezzibank-webapp/fezzibank-webapp
ENTRYPOINT ["/opt/fezzibank-webapp/fezzibank-webapp"]
