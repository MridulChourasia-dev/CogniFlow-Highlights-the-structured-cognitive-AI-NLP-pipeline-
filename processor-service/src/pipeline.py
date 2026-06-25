import re
import os
import logging
from typing import Dict, Any, List
from transformers import pipeline

# Configure logging
logging.basicConfig(level=logging.INFO)

# Initialize summarizer
SUMMARIZER = None
if os.environ.get("DISABLE_TRANSFORMERS_SUMMARIZER") != "true":
    try:
        logging.info("Initializing Hugging Face T5-small summarization pipeline...")
        SUMMARIZER = pipeline("summarization", model="t5-small")
        logging.info("Hugging Face T5-small summarizer loaded successfully.")
    except Exception as e:
        logging.warning(f"Could not load Hugging Face summarizer: {e}. Fallback to heuristics will be used.")


# Regex patterns for key entities
EMAIL_REGEX = re.compile(r'[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}')
PHONE_REGEX = re.compile(r'\+?\d{1,4}[-.\s]?\(?\d{1,3}?\)?[-.\s]?\d{1,4}[-.\s]?\d{1,4}[-.\s]?\d{1,9}')
DATE_REGEX = re.compile(r'\b(?:\d{1,2}[-/]\d{1,2}[-/]\d{2,4})|(?:\d{4}[-/]\d{1,2}[-/]\d{1,2})|(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+\d{1,2},?\s+\d{4}\b', re.IGNORECASE)
MONEY_REGEX = re.compile(r'\$\s*\d+(?:,\d{3})*(?:\.\d{2})?|\b\d+(?:,\d{3})*(?:\.\d{2})?\s*(?:USD|EUR|GBP|INR)\b')

def classify_document_type(text: str) -> str:
    """Classifies the document type based on keywords."""
    text_lower = text.lower()
    if any(k in text_lower for k in ["invoice", "bill to", "amount due", "purchase order", "invoice number"]):
        return "Invoice"
    elif any(k in text_lower for k in ["agreement", "contract", "parties", "hereby", "terms and conditions"]):
        return "Contract"
    elif any(k in text_lower for k in ["resume", "cv", "skills", "experience", "education", "employment history"]):
        return "Resume"
    elif any(k in text_lower for k in ["minutes", "meeting", "attendees", "agenda", "discussion"]):
        return "Meeting Minutes"
    return "General Document"

def extract_entities(text: str) -> Dict[str, Any]:
    """Extracts entities like emails, phones, dates, and currency amounts."""
    emails = list(set(EMAIL_REGEX.findall(text)))[:5]
    phones = list(set(PHONE_REGEX.findall(text)))[:5]
    dates = list(set(DATE_REGEX.findall(text)))[:5]
    money = list(set(MONEY_REGEX.findall(text)))[:5]
    
    # Extract metadata like client/org names if found
    orgs = []
    org_matches = re.findall(r'(?:Company|Corporation|Corp\.|Inc\.|LLC|Ltd\.)\s+([A-Z][a-zA-Z0-9\s]+)', text)
    org_matches_prefix = re.findall(r'([A-Z][a-zA-Z0-9\s&]+)\s+(?:Company|Corporation|Corp\.|Inc\.|LLC|Ltd\.)', text)
    orgs = list(set(org_matches + org_matches_prefix))[:3]

    return {
        "emails": emails,
        "phone_numbers": phones,
        "dates": dates,
        "monetary_amounts": money,
        "organizations": orgs,
        "document_type": classify_document_type(text)
    }

def _generate_heuristic_summary(clean_text: str) -> str:
    """Generates a fallback summary using heuristic sentence selection."""
    lines = [line.strip() for line in clean_text.split('\n') if line.strip()]
    
    # Try to find a section labeled 'summary', 'overview', or 'abstract'
    for i, line in enumerate(lines):
        line_lower = line.lower()
        if (line_lower.startswith("summary:") or line_lower.startswith("overview:") or line_lower.startswith("executive summary:")) and len(line) > 15:
            return line.split(':', 1)[1].strip()
        if line_lower in ["summary", "overview", "executive summary", "abstract"] and i + 1 < len(lines):
            # Gather next couple of lines
            summary_lines = []
            for j in range(i + 1, min(i + 4, len(lines))):
                if lines[j].lower() in ["key terms", "details", "contact", "background", "discussion"]:
                    break
                summary_lines.append(lines[j])
            if summary_lines:
                return " ".join(summary_lines)

    # Fallback: Extract the first 3 non-empty sentences or headers
    sentences = []
    for line in lines[:5]:
        # Filter out very short lines like bullet points or numbers unless it's the only thing
        if len(line) > 20:
            sentences.append(line)
        if len(sentences) >= 3:
            break
            
    if not sentences:
        sentences = lines[:2]
        
    summary = " ".join(sentences)
    if len(summary) > 250:
        summary = summary[:247] + "..."
    return summary

def generate_summary(text: str) -> str:
    """Generates a summary using Hugging Face Transformers if possible, otherwise falls back to heuristics."""
    clean_text = text.replace('\r', '').strip()
    if not clean_text:
        return "Empty document."

    word_count = len(clean_text.split())
    if SUMMARIZER is None or word_count < 30:
        return _generate_heuristic_summary(clean_text)

    try:
        input_text = "summarize: " + clean_text
        summary_results = SUMMARIZER(
            input_text,
            max_length=min(150, max(30, word_count // 2)),
            min_length=15,
            do_sample=False
        )
        if summary_results and "summary_text" in summary_results[0]:
            return summary_results[0]["summary_text"].strip()
    except Exception as e:
        logging.error(f"Error during Transformers summarization: {e}. Falling back to heuristics.")
    
    return _generate_heuristic_summary(clean_text)

def process_document(text: str) -> Dict[str, Any]:
    """Runs the document processing pipeline."""
    entities = extract_entities(text)
    summary = generate_summary(text)
    return {
        "status": "success",
        "entities": entities,
        "summary": summary,
        "word_count": len(text.split()),
        "character_count": len(text)
    }
