FROM python:3.13-alpine AS builder

WORKDIR /app

RUN apk add --no-cache build-base

RUN pip install --no-cache-dir --upgrade pip

COPY requirements.txt .

RUN pip install --no-cache-dir --user -r requirements.txt

FROM python:3.13-alpine

WORKDIR /app

COPY --from=builder /root/.local /root/.local

ENV PATH=/root/.local/bin:$PATH \
    AI_SERVICE_GH_ENDPOINT=endpoint \
    AI_SERVICE_GH_API_KEY=key \
    AI_SERVICE_SERVER_PORT=50051

COPY . .

CMD ["python", "server.py"]
