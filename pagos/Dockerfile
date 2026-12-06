FROM golang:1.27.4 AS compilacion

WORKDIR /src
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /pagos .

FROM gcr.io/distroless/static-debian13:nonroot

WORKDIR /app
COPY --from=compilacion /pagos /app/pagos

USER nonroot:nonroot
EXPOSE 8081

ENTRYPOINT ["/app/pagos"]
