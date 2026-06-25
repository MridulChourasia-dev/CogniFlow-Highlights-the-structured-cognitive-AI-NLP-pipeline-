# DocuFlow: AI-Powered Smart Document Processing Pipeline

DocuFlow is an enterprise-grade document ingestion and processing platform. It demonstrates how to build and connect a high-performance **Go API Gateway & Web Server** with a **Python AI & Natural Language Processing (NLP) Service**.

## Architecture Overview

```
 ┌──────────────────────────────────────────────────────────┐
 │                     Client Dashboard                     │
 │          (Vanilla HTML5 / Modern CSS / JS App)          │
 └────────────────────────────┬─────────────────────────────┘
                              │ Uploads & List Queries
                              ▼
 ┌──────────────────────────────────────────────────────────┐
 │                    Go Gateway Service                    │
 │                       (Port 8080)                        │
 └──────┬───────────────────────────────────────────┬───────┘
        │                                           │
        │ Writes Metadata                           │ REST API Call (/process)
        ▼                                           ▼
 ┌──────────────┐                          ┌────────────────┐
 │ SQLite DB    │                          │   Python AI    │
 │ (docuflow.db)│                          │Processor Service│
 └──────────────┘                          │  (Port 5000)   │
                                           └────────────────┘
```

1. **Go Gateway Service**: Handles incoming HTTP requests, serves the frontend dashboard, processes file uploads, manages the SQLite database, and orchestrates asynchronous extraction jobs via an in-memory worker queue.
2. **Python AI Processor**: Exposes a FastAPI endpoint that runs regex-based tokenizers, keyword classifiers, and NLP summaries to extract dates, email addresses, phone numbers, monetary values, and company names.
3. **Responsive Web Dashboard**: A cyberpunk/glassmorphic web dashboard providing live statistics (Success Rates, Queue counts, total files processed), drag-and-drop file upload, and a tabbed document analytics interface.

---

## Folder Structure

```
g:/pratice_project/
├── docker-compose.yml            # Multi-container Orchestration
│
├── gateway-service/              # Go Gateway Service (Web Server + DB + Queue)
│   ├── cmd/
│   │   └── server/main.go        # Main application bootstrap
│   ├── internal/
│   │   ├── api/                  # HTTP Routers & API Handlers
│   │   ├── model/                # Structs representing DB schema & APIs
│   │   ├── queue/                # Worker queue and background dispatcher
│   │   └── store/                # SQLite storage layer (Pure-Go SQLite)
│   ├── static/                   # Frontend assets
│   │   ├── css/styles.css        # Premium glassmorphic styles
│   │   ├── js/app.js             # API polling and drag-and-drop handlers
│   │   └── index.html            # Dashboard HTML
│   ├── Dockerfile                # Production Docker configuration
│   └── go.mod                    # Go dependencies
│
└── processor-service/            # Python Processor Service (AI / NLP Core)
    ├── src/
    │   ├── config.py             # Server host/port configurations
    │   ├── main.py               # FastAPI server routing
    │   └── pipeline.py           # NLP extraction rules
    ├── Dockerfile                # Docker configuration
    └── requirements.txt          # Python dependencies
```

---

## Local Setup (Without Docker)

To run this project locally, make sure you have **Go 1.21+** and **Python 3.10+** installed.

### 1. Start the Python AI Processor
Navigate to `processor-service`:
```bash
cd processor-service

# Create and activate virtual environment (optional but recommended)
python -m venv venv
venv\Scripts\activate      # Windows

# Install requirements
pip install -r requirements.txt

# Run the FastAPI server
python src/main.py
```
*The service will start on [http://localhost:5000](http://localhost:5000).*

### 2. Start the Go Gateway Service
Navigate to `gateway-service`:
```bash
cd gateway-service

# Run Go modules resolver to download dependencies (google/uuid & sqlite)
go mod tidy

# Run the Gateway server
go run cmd/server/main.go
```
*The server will start on [http://localhost:8080](http://localhost:8080).*

### 3. Open the Dashboard
Navigate to [http://localhost:8080](http://localhost:8080) in your web browser. Try uploading files:
- `.txt` files will have their text processed directly.
- `.pdf`, `.docx`, or other files will have their text simulated dynamically based on document signatures (e.g. naming the file `invoice_june.pdf` will run a mock PDF extractor yielding a highly realistic invoice schema, while `cv_john.docx` will simulate a resume).

---

## Docker Compose Setup (Single Command)

If you have Docker and Docker Compose installed:

```bash
docker-compose up --build
```
This builds and starts both the Go Gateway and the Python Processor services.
- Gateway UI & API: [http://localhost:8080](http://localhost:8080)
- Python API docs: [http://localhost:5000/docs](http://localhost:5000/docs)
- SQLite database is persisted in a Docker volume named `docuflow-data`.
