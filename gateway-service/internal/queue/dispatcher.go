package queue

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"docuflow/gateway/internal/model"
	"docuflow/gateway/internal/store"
)

type Dispatcher struct {
	store        *store.Store
	processorURL string
	jobQueue     chan string
	workerCount  int
	quit         chan struct{}
	onUpdate     func(doc *model.Document)
}

type ProcessorRequest struct {
	Text string `json:"text"`
}

type ProcessorResponse struct {
	Status         string                 `json:"status"`
	Summary        string                 `json:"summary"`
	WordCount      int                    `json:"word_count"`
	CharCount      int                    `json:"character_count"`
	Entities       model.DocumentEntities `json:"entities"`
	Detail         string                 `json:"detail,omitempty"` // For validation error detail
}

func NewDispatcher(s *store.Store, processorURL string, workerCount int, onUpdate func(doc *model.Document)) *Dispatcher {
	return &Dispatcher{
		store:        s,
		processorURL: processorURL,
		jobQueue:     make(chan string, 100),
		workerCount:  workerCount,
		quit:         make(chan struct{}),
		onUpdate:     onUpdate,
	}
}

// Start boots the background workers.
func (d *Dispatcher) Start() {
	for i := 0; i < d.workerCount; i++ {
		go d.worker(i)
	}
	log.Printf("Started %d background processing workers", d.workerCount)
}

// Stop shuts down the worker pool.
func (d *Dispatcher) Stop() {
	close(d.quit)
}

// QueueJob adds a document ID to the processing queue.
func (d *Dispatcher) QueueJob(docID string) {
	d.jobQueue <- docID
}

func (d *Dispatcher) worker(id int) {
	for {
		select {
		case docID := <-d.jobQueue:
			d.process(docID)
		case <-d.quit:
			return
		}
	}
}

func (d *Dispatcher) process(docID string) {
	log.Printf("[Worker] Processing document ID: %s", docID)

	// 1. Fetch document from db
	doc, err := d.store.GetDocument(docID)
	if err != nil {
		log.Printf("[Worker] Error fetching document %s: %v", docID, err)
		return
	}
	if doc == nil {
		log.Printf("[Worker] Document %s not found in db", docID)
		return
	}

	// 2. TEXT_EXTRACTED stage
	doc.Status = model.StatusProcessing
	doc.PipelineStage = model.StageTextExtracted
	_ = d.store.UpdateDocumentStageAndStatus(docID, model.StageTextExtracted, model.StatusProcessing, "")
	d.notifyUpdate(docID)
	time.Sleep(600 * time.Millisecond)

	// 3. CLASSIFYING stage
	doc.PipelineStage = model.StageClassifying
	_ = d.store.UpdateDocumentStage(docID, model.StageClassifying)
	d.notifyUpdate(docID)
	time.Sleep(600 * time.Millisecond)

	// 4. EXTRACTING_ENTITIES stage
	doc.PipelineStage = model.StageExtractingEntities
	_ = d.store.UpdateDocumentStage(docID, model.StageExtractingEntities)
	d.notifyUpdate(docID)

	// Make HTTP request to Python service
	log.Printf("[Worker] Sending request to processor for document: %s", doc.FileName)
	res, err := d.callProcessor(doc.ExtractedText)
	if err != nil {
		log.Printf("[Worker] Processing failed for %s: %v", docID, err)
		doc.Status = model.StatusFailed
		doc.PipelineStage = model.StageFailed
		doc.ErrorMessage = err.Error()
		_ = d.store.UpdateDocumentStageAndStatus(docID, model.StageFailed, model.StatusFailed, err.Error())
		d.notifyUpdate(docID)
		return
	}
	time.Sleep(600 * time.Millisecond)

	// 5. SUMMARIZING stage
	doc.PipelineStage = model.StageSummarizing
	_ = d.store.UpdateDocumentStage(docID, model.StageSummarizing)
	d.notifyUpdate(docID)
	time.Sleep(600 * time.Millisecond)

	// 6. Save results and set status to COMPLETED
	log.Printf("[Worker] Successfully processed %s. Summarizing...", docID)
	err = d.store.UpdateDocumentResults(docID, res.Summary, res.WordCount, res.CharCount, res.Entities)
	if err != nil {
		log.Printf("[Worker] Error saving processing results for %s: %v", docID, err)
		doc.Status = model.StatusFailed
		doc.PipelineStage = model.StageFailed
		doc.ErrorMessage = fmt.Sprintf("Failed to save results: %v", err)
		_ = d.store.UpdateDocumentStageAndStatus(docID, model.StageFailed, model.StatusFailed, doc.ErrorMessage)
	}
	
	d.notifyUpdate(docID)
}

func (d *Dispatcher) notifyUpdate(docID string) {
	if d.onUpdate == nil {
		return
	}
	doc, err := d.store.GetDocument(docID)
	if err == nil && doc != nil {
		d.onUpdate(doc)
	}
}

func (d *Dispatcher) callProcessor(text string) (*ProcessorResponse, error) {
	reqPayload := ProcessorRequest{Text: text}
	jsonBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	url := fmt.Sprintf("%s/process", d.processorURL)

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to processor service: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ProcessorResponse
		_ = json.Unmarshal(bodyBytes, &errResp)
		errMsg := errResp.Detail
		if errMsg == "" {
			errMsg = string(bodyBytes)
		}
		return nil, fmt.Errorf("processor service returned status %d: %s", resp.StatusCode, errMsg)
	}

	var procRes ProcessorResponse
	if err := json.Unmarshal(bodyBytes, &procRes); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &procRes, nil
}
