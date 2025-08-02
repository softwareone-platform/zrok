FROM python:3.11-slim

WORKDIR /app

# Install Flask
RUN pip install flask

# Copy validation server
COPY example-validation-server.py .

# Expose port
EXPOSE 8080

# Run the server
CMD ["python", "example-validation-server.py"]
