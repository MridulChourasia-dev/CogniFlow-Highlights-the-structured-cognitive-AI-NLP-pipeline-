package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"docuflow/gateway/internal/model"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

// NewStore initializes database and creates schema if missing.
func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create table query (with pipeline_stage and tags columns)
	query := `
	CREATE TABLE IF NOT EXISTS documents (
		id TEXT PRIMARY KEY,
		file_name TEXT NOT NULL,
		status TEXT NOT NULL,
		pipeline_stage TEXT,
		tags TEXT,
		summary TEXT,
		word_count INTEGER,
		char_count INTEGER,
		extracted_text TEXT,
		entities TEXT,
		error_message TEXT,
		created_at DATETIME,
		updated_at DATETIME
	);`

	if _, err := db.Exec(query); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	// Dynamic migration to add missing columns to existing databases
	_, _ = db.Exec("ALTER TABLE documents ADD COLUMN pipeline_stage TEXT;")
	_, _ = db.Exec("ALTER TABLE documents ADD COLUMN tags TEXT;")

	return &Store{db: db}, nil
}

// Close closes the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// SaveDocument inserts a new document record.
func (s *Store) SaveDocument(doc *model.Document) error {
	entitiesJSON, err := json.Marshal(doc.Entities)
	if err != nil {
		return fmt.Errorf("failed to marshal entities: %w", err)
	}

	tagsJSON, err := json.Marshal(doc.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	query := `
	INSERT INTO documents (id, file_name, status, pipeline_stage, tags, summary, word_count, char_count, extracted_text, entities, error_message, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = s.db.Exec(
		query,
		doc.ID,
		doc.FileName,
		doc.Status,
		doc.PipelineStage,
		string(tagsJSON),
		doc.Summary,
		doc.WordCount,
		doc.CharCount,
		doc.ExtractedText,
		string(entitiesJSON),
		doc.ErrorMessage,
		doc.CreatedAt,
		doc.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert document: %w", err)
	}
	return nil
}

// GetDocument retrieves a document by ID.
func (s *Store) GetDocument(id string) (*model.Document, error) {
	query := `
	SELECT id, file_name, status, pipeline_stage, tags, summary, word_count, char_count, extracted_text, entities, error_message, created_at, updated_at
	FROM documents WHERE id = ?`

	row := s.db.QueryRow(query, id)

	var doc model.Document
	var entitiesStr string
	var summary, extractedText, errMsg, pipelineStage, tagsStr sql.NullString
	var wordCount, charCount sql.NullInt64
	var createdAt, updatedAt time.Time

	err := row.Scan(
		&doc.ID,
		&doc.FileName,
		&doc.Status,
		&pipelineStage,
		&tagsStr,
		&summary,
		&wordCount,
		&charCount,
		&extractedText,
		&entitiesStr,
		&errMsg,
		&createdAt,
		&updatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to query document: %w", err)
	}

	doc.PipelineStage = pipelineStage.String
	doc.Summary = summary.String
	doc.WordCount = int(wordCount.Int64)
	doc.CharCount = int(charCount.Int64)
	doc.ExtractedText = extractedText.String
	doc.ErrorMessage = errMsg.String
	doc.CreatedAt = createdAt
	doc.UpdatedAt = updatedAt

	doc.Tags = []string{}
	if tagsStr.String != "" {
		_ = json.Unmarshal([]byte(tagsStr.String), &doc.Tags)
	}

	if entitiesStr != "" {
		if err := json.Unmarshal([]byte(entitiesStr), &doc.Entities); err != nil {
			return nil, fmt.Errorf("failed to unmarshal entities: %w", err)
		}
	}

	return &doc, nil
}

// ListDocuments returns filtered documents ordered by creation date desc.
func (s *Store) ListDocuments(q, docType, status, tag string) ([]*model.Document, error) {
	query := `
	SELECT id, file_name, status, pipeline_stage, tags, summary, word_count, char_count, entities, error_message, created_at, updated_at
	FROM documents WHERE 1=1`

	var args []interface{}

	if q != "" {
		query += " AND (file_name LIKE ? OR extracted_text LIKE ? OR summary LIKE ?)"
		likeArg := "%" + q + "%"
		args = append(args, likeArg, likeArg, likeArg)
	}

	if docType != "" {
		query += " AND json_extract(entities, '$.document_type') = ?"
		args = append(args, docType)
	}

	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}

	if tag != "" {
		query += " AND tags LIKE ?"
		args = append(args, `%"`+tag+`"%`)
	}

	query += " ORDER BY created_at DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query documents: %w", err)
	}
	defer rows.Close()

	var docs []*model.Document
	for rows.Next() {
		var doc model.Document
		var entitiesStr string
		var summary, errMsg, pipelineStage, tagsStr sql.NullString
		var wordCount, charCount sql.NullInt64
		var createdAt, updatedAt time.Time

		err := rows.Scan(
			&doc.ID,
			&doc.FileName,
			&doc.Status,
			&pipelineStage,
			&tagsStr,
			&summary,
			&wordCount,
			&charCount,
			&entitiesStr,
			&errMsg,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document row: %w", err)
		}

		doc.PipelineStage = pipelineStage.String
		doc.Summary = summary.String
		doc.WordCount = int(wordCount.Int64)
		doc.CharCount = int(charCount.Int64)
		doc.ErrorMessage = errMsg.String
		doc.CreatedAt = createdAt
		doc.UpdatedAt = updatedAt

		doc.Tags = []string{}
		if tagsStr.String != "" {
			_ = json.Unmarshal([]byte(tagsStr.String), &doc.Tags)
		}

		if entitiesStr != "" {
			_ = json.Unmarshal([]byte(entitiesStr), &doc.Entities)
		}

		docs = append(docs, &doc)
	}

	return docs, nil
}

// UpdateDocumentStatus updates the status and error message fields.
func (s *Store) UpdateDocumentStatus(id string, status string, errMsg string) error {
	query := `UPDATE documents SET status = ?, error_message = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.Exec(query, status, errMsg, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update document status: %w", err)
	}
	return nil
}

// UpdateDocumentStage updates the pipeline stage of a document.
func (s *Store) UpdateDocumentStage(id string, stage string) error {
	query := `UPDATE documents SET pipeline_stage = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.Exec(query, stage, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update document stage: %w", err)
	}
	return nil
}

// UpdateDocumentStageAndStatus updates both status and stage.
func (s *Store) UpdateDocumentStageAndStatus(id string, stage string, status string, errMsg string) error {
	query := `UPDATE documents SET pipeline_stage = ?, status = ?, error_message = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.Exec(query, stage, status, errMsg, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update stage and status: %w", err)
	}
	return nil
}

// UpdateDocumentTags updates the custom tags for a document.
func (s *Store) UpdateDocumentTags(id string, tags []string) error {
	if tags == nil {
		tags = []string{}
	}
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	query := `UPDATE documents SET tags = ?, updated_at = ? WHERE id = ?`
	_, err = s.db.Exec(query, string(tagsJSON), time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update document tags: %w", err)
	}
	return nil
}

// UpdateDocumentResults updates processing results: summary, counts, entities, and sets status/stage to COMPLETED.
func (s *Store) UpdateDocumentResults(id string, summary string, wordCount int, charCount int, entities model.DocumentEntities) error {
	entitiesJSON, err := json.Marshal(entities)
	if err != nil {
		return fmt.Errorf("failed to marshal entities: %w", err)
	}

	query := `
	UPDATE documents 
	SET status = ?, pipeline_stage = ?, summary = ?, word_count = ?, char_count = ?, entities = ?, error_message = '', updated_at = ?
	WHERE id = ?`

	_, err = s.db.Exec(
		query,
		model.StatusCompleted,
		model.StageCompleted,
		summary,
		wordCount,
		charCount,
		string(entitiesJSON),
		time.Now(),
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update document results: %w", err)
	}
	return nil
}

// GetMetadata returns unique document types and custom tags.
func (s *Store) GetMetadata() ([]string, []string, error) {
	// Query unique document types
	typeQuery := `
	SELECT DISTINCT json_extract(entities, '$.document_type')
	FROM documents 
	WHERE status = 'COMPLETED' AND json_extract(entities, '$.document_type') IS NOT NULL AND json_extract(entities, '$.document_type') != ''`

	typeRows, err := s.db.Query(typeQuery)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query unique types: %w", err)
	}
	defer typeRows.Close()

	var docTypes []string
	for typeRows.Next() {
		var t string
		if err := typeRows.Scan(&t); err == nil && t != "" {
			docTypes = append(docTypes, t)
		}
	}

	// Query tags
	tagQuery := `SELECT tags FROM documents WHERE tags IS NOT NULL AND tags != ''`
	tagRows, err := s.db.Query(tagQuery)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query tags: %w", err)
	}
	defer tagRows.Close()

	tagMap := make(map[string]bool)
	for tagRows.Next() {
		var tStr string
		if err := tagRows.Scan(&tStr); err == nil && tStr != "" {
			var docTags []string
			if err := json.Unmarshal([]byte(tStr), &docTags); err == nil {
				for _, tag := range docTags {
					tagMap[strings.TrimSpace(tag)] = true
				}
			}
		}
	}

	var tags []string
	for tag := range tagMap {
		if tag != "" {
			tags = append(tags, tag)
		}
	}

	return docTypes, tags, nil
}
