package model

import "time"

// Document status constants
const (
	StatusPending    = "PENDING"
	StatusProcessing = "PROCESSING"
	StatusCompleted  = "COMPLETED"
	StatusFailed     = "FAILED"
)

// Pipeline stage constants
const (
	StageIngested           = "INGESTED"
	StageTextExtracted      = "TEXT_EXTRACTED"
	StageClassifying        = "CLASSIFYING"
	StageExtractingEntities = "EXTRACTING_ENTITIES"
	StageSummarizing        = "SUMMARIZING"
	StageCompleted          = "COMPLETED"
	StageFailed             = "FAILED"
)

// DocumentEntities represents the key structured data extracted by the AI processor.
type DocumentEntities struct {
	Emails          []string `json:"emails"`
	PhoneNumbers    []string `json:"phone_numbers"`
	Dates           []string `json:"dates"`
	MonetaryAmounts []string `json:"monetary_amounts"`
	Organizations   []string `json:"organizations"`
	DocumentType    string   `json:"document_type"`
}

// Document represents the database model and API payload for a document processing job.
type Document struct {
	ID            string           `json:"id"`
	FileName      string           `json:"file_name"`
	Status        string           `json:"status"`
	PipelineStage string           `json:"pipeline_stage"`
	Tags          []string         `json:"tags"`
	Summary       string           `json:"summary"`
	WordCount     int              `json:"word_count"`
	CharCount     int              `json:"char_count"`
	ExtractedText string           `json:"extracted_text"`
	Entities      DocumentEntities `json:"entities"`
	ErrorMessage  string           `json:"error_message,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}
