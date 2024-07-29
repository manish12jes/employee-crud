FROM golang:1.11 as builder

WORKDIR /app

# Copying go.mod & go.sum and then download dependencies
# Running it in separate commands allow it to be cached if there's no changes within that 2 files
COPY go.* ./
RUN go mod download

# Finally, add everything else and then build.
COPY main.go main.go
COPY component component
COPY controller controller
COPY helper helper
COPY model model
COPY repository repository
COPY route route
COPY service service

RUN CGO_ENABLED=0 go build -v -o hyperapi main.go
RUN CGO_ENABLED=0 go build -v -o hyper-cli service/console/hyper-cli.go


# -------------------------------------


FROM alpine:latest

MAINTAINER SRE TEAM of Mataharimall (geeks@mataharimall.com)

RUN apk update && apk add ca-certificates

# change timezone
RUN apk add --update tzdata
ENV TZ=Asia/Jakarta

# for log
RUN mkdir -p /var/log/hyperapi/

RUN mkdir -p /app
WORKDIR /app

COPY --from=builder /app/hyperapi /app
COPY --from=builder /app/hyper-cli /app

COPY templates /app/templates
COPY config.yaml /app

ENV PATH=${PATH}:/app
ENV APP_ENV=staging

EXPOSE 8080