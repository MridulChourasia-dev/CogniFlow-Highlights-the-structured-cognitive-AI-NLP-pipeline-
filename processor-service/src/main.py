import uvicorn
from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
import config
import pipeline

app = FastAPI(
    title="DocuFlow AI Processor Service",
    description="Microservice for extracting entities and summarizing text from documents.",
    version="1.0.0"
)

# Enable CORS for local testing/interactions
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

class ProcessRequest(BaseModel):
    text: str

class ProcessResponse(BaseModel):
    status: str
    summary: str
    word_count: int
    character_count: int
    entities: dict

@app.get("/health")
def health_check():
    return {"status": "healthy", "service": "processor-service"}

@app.post("/process", response_model=ProcessResponse)
def process_text(payload: ProcessRequest):
    if not payload.text.strip():
        raise HTTPException(status_code=400, detail="Text content cannot be empty.")
    try:
        result = pipeline.process_document(payload.text)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Pipeline processing failed: {str(e)}")

if __name__ == "__main__":
    uvicorn.run(
        "main:app",
        host=config.HOST,
        port=config.PORT,
        reload=config.DEBUG
    )
