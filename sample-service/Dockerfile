FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 go build -o /bin/sample-service .

FROM gcr.io/distroless/static:nonroot
COPY --from=build /bin/sample-service /sample-service
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/sample-service"]
