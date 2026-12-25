FROM golang:1.26-alpine AS build
ARG SERVICE
WORKDIR /src
COPY . .
RUN cd services/${SERVICE} && go build -o /out/app ./cmd/api

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/app /app/app
ENTRYPOINT ["/app/app"]
