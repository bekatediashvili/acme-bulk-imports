FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/acme-imports .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/acme-imports /usr/local/bin/acme-imports
COPY required /opt/acme-imports/required
WORKDIR /opt/acme-imports
ENTRYPOINT ["acme-imports"]
