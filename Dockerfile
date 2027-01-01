FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /my-project .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /my-project /my-project
EXPOSE 8080
ENTRYPOINT ["/my-project"]
