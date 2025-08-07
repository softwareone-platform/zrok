FROM python:3.11-slim

WORKDIR /app

# Install Flask and curl for healthcheck
RUN pip install flask && apt-get update && apt-get install -y curl && rm -rf /var/lib/apt/lists/*

# Copy validation server
COPY example-validation-server.py .

# Expose port
EXPOSE 8080

# Run the server
CMD ["python", "example-validation-server.py"]
