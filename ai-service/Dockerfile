FROM python:3.12-slim
WORKDIR /app

ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY app ./app

EXPOSE 8090
# Non-root runtime
RUN useradd -m cosmic && chown -R cosmic /app
USER cosmic

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8090"]
