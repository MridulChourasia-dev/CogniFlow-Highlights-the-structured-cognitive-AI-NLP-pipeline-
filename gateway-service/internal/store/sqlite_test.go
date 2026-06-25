package store

import (
	"os"
	"testing"
	"time"

	"docuflow/gateway/internal/model"
)

func TestSQLiteStore(t *testing.T) {
	testDB := "./test_docuflow.db"
	defer os.Remove(testDB)

	// 1. Init Store
	s, err := NewStore(testDB)
	if err != nil {
		t.Fatalf("Failed to init store: %v", err)
	}
	defer s.Close()

	// 2. Insert Document
	doc := &model.Document{
		ID:            "test-uuid-12345",
		FileName:      "test_invoice.txt",
		Status:        model.StatusPending,
		ExtractedText: "Invoice 123 for $500",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	err = s.SaveDocument(doc)
	if err != nil {
		t.Fatalf("Failed to save document: %v", err)
	}

	// 3. Get Document
	retrieved, err := s.GetDocument(doc.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve document: %v", err)
	}
	if retrieved == nil {
		t.Fatalf("Retrieved document is nil")
	}
	if retrieved.FileName != doc.FileName {
		t.Errorf("Expected FileName %s, got %s", doc.FileName, retrieved.FileName)
	}
	if retrieved.Status != model.StatusPending {
		t.Errorf("Expected status %s, got %s", model.StatusPending, retrieved.Status)
	}

	// 4. Update Status
	err = s.UpdateDocumentStatus(doc.ID, model.StatusProcessing, "")
	if err != nil {
		t.Fatalf("Failed to update status: %v", err)
	}

	retrieved, _ = s.GetDocument(doc.ID)
	if retrieved.Status != model.StatusProcessing {
		t.Errorf("Expected status %s, got %s", model.StatusProcessing, retrieved.Status)
	}

	// 5. Update Results
	entities := model.DocumentEntities{
		Emails:          []string{"info@company.com"},
		MonetaryAmounts: []string{"$500"},
		DocumentType:    "Invoice",
	}

	err = s.UpdateDocumentResults(doc.ID, "A short summary description.", 4, 20, entities)
	if err != nil {
		t.Fatalf("Failed to update results: %v", err)
	}

	retrieved, _ = s.GetDocument(doc.ID)
	if retrieved.Status != model.StatusCompleted {
		t.Errorf("Expected status %s, got %s", model.StatusCompleted, retrieved.Status)
	}
	if retrieved.Summary != "A short summary description." {
		t.Errorf("Expected summary mismatch")
	}
	if len(retrieved.Entities.Emails) != 1 || retrieved.Entities.Emails[0] != "info@company.com" {
		t.Errorf("Entities emails mismatch")
	}

	// 6. Test Stage update
	err = s.UpdateDocumentStage(doc.ID, "CLASSIFYING")
	if err != nil {
		t.Fatalf("Failed to update stage: %v", err)
	}
	retrieved, _ = s.GetDocument(doc.ID)
	if retrieved.PipelineStage != "CLASSIFYING" {
		t.Errorf("Expected stage CLASSIFYING, got %s", retrieved.PipelineStage)
	}

	// 7. Test Tags update
	err = s.UpdateDocumentTags(doc.ID, []string{"invoice", "q2"})
	if err != nil {
		t.Fatalf("Failed to update tags: %v", err)
	}
	retrieved, _ = s.GetDocument(doc.ID)
	if len(retrieved.Tags) != 2 || retrieved.Tags[0] != "invoice" || retrieved.Tags[1] != "q2" {
		t.Errorf("Expected tags invoice, q2, got %v", retrieved.Tags)
	}

	// 8. Test ListDocuments filtering
	docs, err := s.ListDocuments("", "", "", "invoice")
	if err != nil {
		t.Fatalf("Failed to list with tag filter: %v", err)
	}
	if len(docs) != 1 {
		t.Errorf("Expected 1 document with tag invoice, got %d", len(docs))
	}

	docs, err = s.ListDocuments("Invoice 123", "", "", "")
	if err != nil {
		t.Fatalf("Failed to list with query filter: %v", err)
	}
	if len(docs) != 1 {
		t.Errorf("Expected 1 document matching text search, got %d", len(docs))
	}

	// 9. Test GetMetadata
	types, tags, err := s.GetMetadata()
	if err != nil {
		t.Fatalf("Failed to get metadata: %v", err)
	}
	if len(types) != 1 || types[0] != "Invoice" {
		t.Errorf("Expected type Invoice, got %v", types)
	}
	if len(tags) != 2 {
		t.Errorf("Expected 2 tags, got %d", len(tags))
	}
}
