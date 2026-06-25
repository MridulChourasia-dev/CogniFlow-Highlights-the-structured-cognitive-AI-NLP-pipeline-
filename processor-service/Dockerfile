FROM python:3.10-slim

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Configure Hugging Face model cache
ENV HF_HOME=/app/.cache
RUN python -c "from transformers import pipeline; pipeline('summarization', model='t5-small')"

COPY . .

EXPOSE 5000

ENV PORT=5000
ENV HOST=0.0.0.0
ENV DEBUG=False

CMD ["python", "src/main.py"]
