FROM alpine:latest

COPY --exclude=test . /app

WORKDIR /app
RUN apk add oras-cli py3-pip
RUN pip install --break-system-packages .

ENTRYPOINT [ "fastapi" ]
CMD [ "run" ]
