FROM docker.io/library/alpine:edge AS build

COPY --exclude=test . /app
WORKDIR /app
RUN apk add go
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o /app/oras-proxy
RUN echo "nonroot:x:65534:65534:nonroot:/home/nonroot:/usr/sbin/nologin" | tee /app/passwd && \
  echo "nonroot:x:65534:nonroot" | tee /app/group

FROM scratch
COPY --from=build /etc/ssl /etc/ssl
COPY --from=build /app/passwd /etc/passwd
COPY --from=build /app/group /etc/group
COPY --from=build /app/oras-proxy /app/oras-proxy
USER nonroot
ENV ORAS_PROXY_HOST=0.0.0.0
ENTRYPOINT [ "/app/oras-proxy" ]
