FROM alpine:latest

COPY --exclude=test . /app
WORKDIR /app
RUN apk add oras-cli py3-pip python3
RUN python3 -m venv /tmp/.venv
RUN /tmp/.venv/bin/pip install .
ENV UVICORN_HOST=0.0.0.0
ENTRYPOINT [ "/tmp/.venv/bin/uvicorn" ]
CMD [ "main:app" ]
