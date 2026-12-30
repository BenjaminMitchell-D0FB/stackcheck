FROM golang:1.27.5-alpine AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -buildvcs=false -o /stackcheck .

FROM scratch
COPY --from=build /stackcheck /stackcheck
ENTRYPOINT ["/stackcheck"]
CMD ["scan"]
