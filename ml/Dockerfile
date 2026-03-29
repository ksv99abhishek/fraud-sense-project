FROM python:3.11-slim

# System deps for scikit-learn / numpy wheels
RUN apt-get update && apt-get install -y --no-install-recommends \
        gcc \
        libgomp1 \
        curl \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Install Python deps first (cached layer)
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copy only the service code.
# fraud_model.pkl and scaler.pkl are mounted at runtime via docker-compose
# volume so they don't need to be baked into the image.
COPY inference_service.py .

EXPOSE 5001

CMD ["gunicorn", "--bind", "0.0.0.0:5001", "--workers", "2", \
     "--timeout", "60", "--access-logfile", "-", "inference_service:app"]
