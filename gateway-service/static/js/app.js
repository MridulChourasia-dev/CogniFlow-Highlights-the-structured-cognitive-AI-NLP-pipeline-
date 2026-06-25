// DocuFlow Dashboard Logic

document.addEventListener('DOMContentLoaded', () => {
    // API Endpoints
    const API_BASE = '/api';

    // State Variables
    let documents = [];
    let selectedDocId = null;
    let pollInterval = null;
    let activePollIds = new Set();
    let ws = null;

    // DOM Elements
    const fileInput = document.getElementById('file-input');
    const uploadDropzone = document.getElementById('upload-dropzone');
    const documentsList = document.getElementById('documents-list');
    const btnRefresh = document.getElementById('btn-refresh');
    
    // Stats elements
    const valTotalDocs = document.getElementById('val-total-docs');
    const valSuccessRate = document.getElementById('val-success-rate');
    const valCompletedCount = document.getElementById('val-completed-count');
    const valQueueActive = document.getElementById('val-queue-active');

    // Drawer elements
    const drawerEmptyState = document.getElementById('drawer-empty-state');
    const drawerActiveState = document.getElementById('drawer-active-state');
    const btnCloseDrawer = document.getElementById('btn-close-drawer');
    const detailDocType = document.getElementById('detail-doc-type');
    const detailFilename = document.getElementById('detail-filename');
    const detailStatusBadge = document.getElementById('detail-status-badge');
    const detailWordCount = document.getElementById('detail-word-count');
    const detailCharCount = document.getElementById('detail-char-count');
    const detailSummaryText = document.getElementById('detail-summary-text');
    const detailErrorBox = document.getElementById('detail-error-box');
    const detailErrorText = document.getElementById('detail-error-text');
    const detailRawText = document.getElementById('detail-raw-text');

    // Filter controls
    const inputSearch = document.getElementById('input-search');
    const filterType = document.getElementById('filter-type');
    const filterStatus = document.getElementById('filter-status');
    const filterTag = document.getElementById('filter-tag');

    // Tags editor
    const inputAddTag = document.getElementById('input-add-tag');

    // Drawer Tabs
    const tabButtons = document.querySelectorAll('.tab-btn');
    const tabContents = document.querySelectorAll('.tab-content');

    // Entity lists
    const pillsOrgs = document.getElementById('pills-orgs');
    const pillsMoney = document.getElementById('pills-money');
    const pillsEmails = document.getElementById('pills-emails');
    const pillsDates = document.getElementById('pills-dates');
    const pillsPhones = document.getElementById('pills-phones');

    // 1. Initial Load
    fetchDocuments();
    fetchMetadata();
    connectWebSocket();
    startQueuePolling();

    // 2. Event Listeners
    btnRefresh.addEventListener('click', () => {
        fetchDocuments();
        fetchMetadata();
    });

    // Search and filter listeners
    inputSearch.addEventListener('input', debounce(fetchDocuments, 300));
    filterType.addEventListener('change', fetchDocuments);
    filterStatus.addEventListener('change', fetchDocuments);
    filterTag.addEventListener('change', fetchDocuments);
    
    // Close Drawer
    btnCloseDrawer.addEventListener('click', () => {
        selectedDocId = null;
        drawerActiveState.classList.add('hidden');
        drawerEmptyState.classList.remove('hidden');
        document.querySelectorAll('#documents-list tr').forEach(tr => tr.classList.remove('active-row'));
    });

    // Tab switcher
    tabButtons.forEach(btn => {
        btn.addEventListener('click', () => {
            const targetTab = btn.getAttribute('data-tab');
            
            tabButtons.forEach(b => b.classList.remove('active'));
            tabContents.forEach(c => c.classList.remove('active'));
            
            btn.classList.add('active');
            document.getElementById(targetTab).classList.add('active');
        });
    });

    // Dropzone Click & Drag-Drop Events
    uploadDropzone.addEventListener('click', () => fileInput.click());
    
    fileInput.addEventListener('change', (e) => {
        if (e.target.files.length > 0) {
            handleFileUpload(e.target.files[0]);
        }
    });

    uploadDropzone.addEventListener('dragover', (e) => {
        e.preventDefault();
        uploadDropzone.classList.add('dragover');
    });

    ['dragleave', 'dragend', 'drop'].forEach(eventName => {
        uploadDropzone.addEventListener(eventName, () => {
            uploadDropzone.classList.remove('dragover');
        });
    });

    uploadDropzone.addEventListener('drop', (e) => {
        e.preventDefault();
        if (e.dataTransfer.files.length > 0) {
            handleFileUpload(e.dataTransfer.files[0]);
        }
    });

    // Custom tag enter handler
    inputAddTag.addEventListener('keydown', async (e) => {
        if (e.key === 'Enter') {
            e.preventDefault();
            const tagVal = inputAddTag.value.trim();
            if (tagVal && selectedDocId) {
                const doc = documents.find(d => d.id === selectedDocId);
                if (doc) {
                    const updatedTags = [...(doc.tags || [])];
                    if (!updatedTags.includes(tagVal)) {
                        updatedTags.push(tagVal);
                        inputAddTag.value = '';
                        await saveTags(doc.id, updatedTags);
                    }
                }
            }
        }
    });

    // 3. API Communication Functions

    async function fetchDocuments() {
        try {
            const query = new URLSearchParams();
            const searchVal = inputSearch.value;
            const typeVal = filterType.value;
            const statusVal = filterStatus.value;
            const tagVal = filterTag.value;
            
            if (searchVal) query.append('q', searchVal);
            if (typeVal) query.append('type', typeVal);
            if (statusVal) query.append('status', statusVal);
            if (tagVal) query.append('tag', tagVal);

            const response = await fetch(`${API_BASE}/documents?${query.toString()}`);
            if (!response.ok) throw new Error('Network response not ok');
            documents = await response.json();
            renderDocumentsList();
            updateStats();
        } catch (error) {
            console.error('Error fetching documents:', error);
        }
    }

    async function fetchMetadata() {
        try {
            const response = await fetch(`${API_BASE}/metadata`);
            if (!response.ok) throw new Error('Failed to fetch metadata');
            const data = await response.json();
            
            const selectedType = filterType.value;
            const selectedTag = filterTag.value;
            
            filterType.innerHTML = '<option value="">All Classifications</option>' + 
                data.document_types.map(t => `<option value="${t}" ${t === selectedType ? 'selected' : ''}>${t}</option>`).join('');
                
            filterTag.innerHTML = '<option value="">All Tags</option>' + 
                data.tags.map(t => `<option value="${t}" ${t === selectedTag ? 'selected' : ''}>${t}</option>`).join('');
        } catch (error) {
            console.error('Error loading metadata:', error);
        }
    }

    async function fetchDocumentDetails(id, isAutoUpdate = false) {
        try {
            const response = await fetch(`${API_BASE}/documents/${id}`);
            if (!response.ok) throw new Error('Failed to fetch details');
            const doc = await response.json();
            
            updateLocalDocument(doc);

            if (doc.status === 'COMPLETED' || doc.status === 'FAILED') {
                activePollIds.delete(id);
            }
        } catch (error) {
            console.error(`Error loading details for ${id}:`, error);
        }
    }

    async function handleFileUpload(file) {
        const formData = new FormData();
        formData.append('file', file);

        const progressBar = document.getElementById('upload-progress');
        progressBar.style.width = '30%';

        try {
            const response = await fetch(`${API_BASE}/documents`, {
                method: 'POST',
                body: formData
            });

            if (!response.ok) {
                const errMsg = await response.text();
                throw new Error(errMsg || 'Upload failed');
            }

            progressBar.style.width = '100%';
            setTimeout(() => { progressBar.style.width = '0%'; }, 1500);

            const newDoc = await response.json();
            
            documents.unshift(newDoc);
            renderDocumentsList();
            updateStats();
            selectDocument(newDoc.id);

            activePollIds.add(newDoc.id);
        } catch (error) {
            progressBar.style.width = '0%';
            alert(`Upload failed: ${error.message}`);
        }
    }

    async function saveTags(docId, tags) {
        try {
            const response = await fetch(`${API_BASE}/documents/${docId}/tags`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ tags })
            });
            if (!response.ok) throw new Error('Failed to update tags');
            
            if (ws === null) {
                fetchDocumentDetails(docId);
            }
        } catch (e) {
            console.error('Error saving tags:', e);
            alert('Failed to save tag: ' + e.message);
        }
    }

    // 4. WebSocket Manager

    function connectWebSocket() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/ws/events`;
        
        ws = new WebSocket(wsUrl);
        
        ws.onopen = () => {
            console.log('[WebSocket] Connected');
            if (pollInterval) clearInterval(pollInterval);
        };
        
        ws.onmessage = (event) => {
            try {
                const msg = JSON.parse(event.data);
                if (msg.event === 'document_updated') {
                    const doc = msg.data;
                    updateLocalDocument(doc);
                }
            } catch (e) {
                console.error('[WebSocket] Message parsing error:', e);
            }
        };
        
        ws.onclose = () => {
            console.log('[WebSocket] Disconnected, reconnecting in 5s...');
            ws = null;
            startQueuePolling();
            setTimeout(connectWebSocket, 5000);
        };

        ws.onerror = (err) => {
            console.error('[WebSocket] Error:', err);
            ws.close();
        };
    }

    function updateLocalDocument(doc) {
        const idx = documents.findIndex(d => d.id === doc.id);
        if (idx !== -1) {
            documents[idx] = doc;
        } else {
            documents.unshift(doc);
        }
        renderDocumentsList();
        updateStats();
        
        if (selectedDocId === doc.id) {
            renderDocumentDetails(doc);
        }
        
        if (doc.status === 'COMPLETED') {
            fetchMetadata();
        }
    }

    // 5. Rendering UI Functions

    function renderDocumentsList() {
        if (documents.length === 0) {
            documentsList.innerHTML = `
                <tr class="empty-row">
                    <td colspan="5">No documents ingested. Upload a file above to begin.</td>
                </tr>
            `;
            return;
        }

        documentsList.innerHTML = documents.map(doc => {
            const statusClass = doc.status.toLowerCase();
            const timeFormatted = new Date(doc.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
            const dateFormatted = new Date(doc.created_at).toLocaleDateString([], { month: 'short', day: 'numeric' });
            
            let statusSpinner = '';
            if (doc.status === 'PROCESSING') {
                statusSpinner = '<span class="spinner"></span>';
            }

            let classificationBadge = '';
            if (doc.status === 'COMPLETED' && doc.entities && doc.entities.document_type) {
                classificationBadge = `<span class="badge badge-classification">${doc.entities.document_type}</span>`;
            } else if (doc.status === 'PROCESSING' || doc.status === 'PENDING') {
                classificationBadge = `<span class="badge" style="background: rgba(255,255,255,0.05); color: var(--text-muted);">${doc.pipeline_stage || doc.status}</span>`;
            } else {
                classificationBadge = `<span class="badge" style="background: rgba(255,255,255,0.05); color: var(--text-muted);">PENDING</span>`;
            }

            const activeClass = selectedDocId === doc.id ? 'active-row' : '';

            return `
                <tr class="${activeClass}" data-id="${doc.id}">
                    <td>
                        <div class="doc-info">
                            <span class="doc-name" title="${doc.file_name}">${doc.file_name}</span>
                            <span class="doc-id">${doc.id.substring(0, 8)}...</span>
                        </div>
                    </td>
                    <td>${classificationBadge}</td>
                    <td>
                        <span class="status-pill ${statusClass}">
                            ${statusSpinner}
                            ${doc.status}
                        </span>
                    </td>
                    <td>
                        <div>${dateFormatted}</div>
                        <div style="font-size: 0.75rem; color: var(--text-muted);">${timeFormatted}</div>
                    </td>
                    <td>
                        <button class="btn btn-detail" data-id="${doc.id}">Analyze</button>
                    </td>
                </tr>
            `;
        }).join('');

        // Re-attach event listeners on table click
        document.querySelectorAll('#documents-list tr').forEach(row => {
            const id = row.getAttribute('data-id');
            if (!id) return;
            
            row.addEventListener('click', (e) => {
                if (e.target.tagName !== 'BUTTON') {
                    selectDocument(id);
                }
            });
        });

        document.querySelectorAll('.btn-detail').forEach(btn => {
            btn.addEventListener('click', (e) => {
                e.stopPropagation();
                selectDocument(btn.getAttribute('data-id'));
            });
        });
    }

    function selectDocument(id) {
        selectedDocId = id;
        
        document.querySelectorAll('#documents-list tr').forEach(tr => {
            if (tr.getAttribute('data-id') === id) {
                tr.classList.add('active-row');
            } else {
                tr.classList.remove('active-row');
            }
        });

        drawerEmptyState.classList.add('hidden');
        drawerActiveState.classList.remove('hidden');

        const doc = documents.find(d => d.id === id);
        if (doc) {
            renderDocumentDetails(doc);
        }

        fetchDocumentDetails(id);
    }

    function renderDocumentDetails(doc) {
        detailFilename.textContent = doc.file_name;
        detailStatusBadge.textContent = doc.status;
        
        detailStatusBadge.className = 'value badge';
        detailStatusBadge.classList.add(doc.status === 'COMPLETED' ? 'badge-classification' : 'status-pill');
        detailStatusBadge.classList.add(doc.status.toLowerCase());

        detailWordCount.textContent = doc.word_count || 0;
        detailCharCount.textContent = doc.char_count || 0;
        detailDocType.textContent = (doc.entities && doc.entities.document_type) ? doc.entities.document_type : 'PENDING';

        // Update Stepper
        updatePipelineStepper(doc);

        // Render custom tags
        renderTagsList(doc);

        // Summary panel state
        if (doc.status === 'COMPLETED') {
            detailSummaryText.textContent = doc.summary || "No summary was generated.";
            detailSummaryText.parentElement.classList.remove('hidden');
            detailErrorBox.classList.add('hidden');
        } else if (doc.status === 'FAILED') {
            detailSummaryText.parentElement.classList.add('hidden');
            detailErrorBox.classList.remove('hidden');
            detailErrorText.textContent = doc.error_message || "An unknown extraction error occurred in the pipeline.";
        } else {
            detailSummaryText.textContent = `Document is in queue. Current stage: [${doc.pipeline_stage || doc.status}]. AI is parsing key content...`;
            detailSummaryText.parentElement.classList.remove('hidden');
            detailErrorBox.classList.add('hidden');
        }

        // Entities panel state
        renderEntitiesList(pillsOrgs, doc.entities ? doc.entities.organizations : [], 'organization');
        renderEntitiesList(pillsMoney, doc.entities ? doc.entities.monetary_amounts : [], 'monetary_amount');
        renderEntitiesList(pillsEmails, doc.entities ? doc.entities.emails : [], 'email');
        renderEntitiesList(pillsDates, doc.entities ? doc.entities.dates : [], 'date');
        renderEntitiesList(pillsPhones, doc.entities ? doc.entities.phone_numbers : [], 'phone_number');

        // Raw text with highlighting
        detailRawText.innerHTML = highlightEntities(doc.extracted_text, doc.entities);

        // Connect hover triggers
        attachEntityInteractions();
    }

    function renderTagsList(doc) {
        const container = document.getElementById('detail-tags-container');
        if (!doc.tags || doc.tags.length === 0) {
            container.innerHTML = '<span class="empty-pills">None</span>';
            return;
        }

        container.innerHTML = doc.tags.map((tag, idx) => `
            <span class="tag-pill">
                ${escapeHTML(tag)}
                <button class="btn-delete-tag" data-index="${idx}" title="Delete tag">&times;</button>
            </span>
        `).join('');

        container.querySelectorAll('.btn-delete-tag').forEach(btn => {
            btn.addEventListener('click', async (e) => {
                e.stopPropagation();
                const index = parseInt(btn.getAttribute('data-index'));
                const updatedTags = [...doc.tags];
                updatedTags.splice(index, 1);
                await saveTags(doc.id, updatedTags);
            });
        });
    }

    function renderEntitiesList(container, list, type) {
        if (!list || list.length === 0) {
            container.innerHTML = '<span class="empty-pills">None detected</span>';
            return;
        }
        
        container.innerHTML = list.map(item => `
            <span class="entity-pill" data-entity="${escapeAttr(item)}" title="Type: ${type.toUpperCase()}. Click to inspect text.">
                <svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
                ${escapeHTML(item)}
            </span>
        `).join('');
    }

    function updatePipelineStepper(doc) {
        const stepper = document.getElementById('pipeline-stepper');
        const steps = stepper.querySelectorAll('.step');
        const lines = stepper.querySelectorAll('.step-line');

        const stages = ['INGESTED', 'TEXT_EXTRACTED', 'CLASSIFYING', 'EXTRACTING_ENTITIES', 'SUMMARIZING'];
        const activeStage = doc.pipeline_stage;
        
        let activeIdx = stages.indexOf(activeStage);
        if (doc.status === 'COMPLETED') {
            activeIdx = 5; 
        }

        steps.forEach((step, idx) => {
            const stage = step.getAttribute('data-stage');
            step.className = 'step'; 

            if (doc.status === 'FAILED' && activeStage === stage) {
                step.classList.add('failed');
            } else if (idx < activeIdx) {
                step.classList.add('completed');
            } else if (idx === activeIdx) {
                step.classList.add('active');
            }
        });

        lines.forEach((line, idx) => {
            line.className = 'step-line';
            if (idx < activeIdx) {
                line.classList.add('completed');
            }
        });
    }

    // 6. Interactive Entity Highlighting Logic

    function highlightEntities(text, entities) {
        if (!text) return "Processing, raw text unavailable.";
        
        let escapedText = escapeHTML(text);
        if (!entities) return escapedText;

        const replacements = [];
        const addReplacements = (items, type) => {
            if (!items) return;
            items.forEach(item => {
                const cleanItem = item.trim();
                if (cleanItem.length > 2) {
                    replacements.push({
                        text: cleanItem,
                        type: type
                    });
                }
            });
        };

        addReplacements(entities.emails, 'email');
        addReplacements(entities.organizations, 'organization');
        addReplacements(entities.monetary_amounts, 'monetary_amount');
        addReplacements(entities.dates, 'date');
        addReplacements(entities.phone_numbers, 'phone_number');

        replacements.sort((a, b) => b.text.length - a.text.length);

        const uniqueReplacements = [];
        const seen = new Set();
        replacements.forEach(r => {
            const key = `${r.text}::${r.type}`;
            if (!seen.has(key)) {
                seen.add(key);
                uniqueReplacements.push(r);
            }
        });

        let output = escapedText;
        const placeholders = [];

        uniqueReplacements.forEach((rep, idx) => {
            const escapedWord = escapeHTML(rep.text);
            const placeholder = `___ENT_PLACEHOLDER_${idx}___`;
            
            const regexTerm = escapedWord.replace(/[-\/\\^$*+?.()|[\]{}]/g, '\\$&');
            const regex = new RegExp(regexTerm, 'g');
            
            if (output.includes(escapedWord)) {
                placeholders.push({
                    placeholder: placeholder,
                    html: `<mark class="entity-highlight ${rep.type}" data-entity="${escapeAttr(rep.text)}" title="${rep.type.toUpperCase()}: ${escapeAttr(rep.text)}">${escapedWord}</mark>`
                });
                output = output.replace(regex, placeholder);
            }
        });

        placeholders.forEach(p => {
            output = output.replace(new RegExp(p.placeholder, 'g'), p.html);
        });

        return output;
    }

    function attachEntityInteractions() {
        const pills = document.querySelectorAll('.entity-pill');
        const highlights = document.querySelectorAll('.entity-highlight');

        pills.forEach(pill => {
            const entValue = pill.getAttribute('data-entity');
            if (!entValue) return;

            pill.addEventListener('mouseenter', () => {
                pill.classList.add('active-pill');
                highlights.forEach(h => {
                    if (h.getAttribute('data-entity') === entValue) {
                        h.classList.add('highlight-selected');
                    }
                });
            });

            pill.addEventListener('mouseleave', () => {
                pill.classList.remove('active-pill');
                highlights.forEach(h => {
                    h.classList.remove('highlight-selected');
                });
            });

            pill.addEventListener('click', () => {
                const textTabBtn = document.querySelector('[data-tab="tab-text"]');
                if (textTabBtn) textTabBtn.click();

                const match = Array.from(highlights).find(h => h.getAttribute('data-entity') === entValue);
                if (match) {
                    match.scrollIntoView({ behavior: 'smooth', block: 'center' });
                    match.style.animation = 'none';
                    setTimeout(() => {
                        match.style.animation = 'stepPulse 0.5s 3 alternate';
                    }, 50);
                }
            });
        });

        highlights.forEach(hl => {
            const entValue = hl.getAttribute('data-entity');
            
            hl.addEventListener('mouseenter', () => {
                hl.classList.add('highlight-selected');
                pills.forEach(p => {
                    if (p.getAttribute('data-entity') === entValue) {
                        p.classList.add('active-pill');
                    }
                });
            });

            hl.addEventListener('mouseleave', () => {
                hl.classList.remove('highlight-selected');
                pills.forEach(p => {
                    p.classList.remove('active-pill');
                });
            });
        });
    }

    // 7. Utility & Stats calculations

    function updateStats() {
        const total = documents.length;
        valTotalDocs.textContent = total;

        const completed = documents.filter(d => d.status === 'COMPLETED').length;
        const failed = documents.filter(d => d.status === 'FAILED').length;
        const active = documents.filter(d => d.status === 'PENDING' || d.status === 'PROCESSING').length;

        valCompletedCount.textContent = completed;
        valQueueActive.textContent = active;

        const finishedJobs = completed + failed;
        if (finishedJobs === 0) {
            valSuccessRate.textContent = '100%';
        } else {
            const rate = Math.round((completed / finishedJobs) * 100);
            valSuccessRate.textContent = `${rate}%`;
        }

        const successCard = document.getElementById('stat-success-card');
        if (failed > 0 && completed === 0) {
            successCard.querySelector('.stat-icon').className = 'stat-icon rose';
        } else {
            successCard.querySelector('.stat-icon').className = 'stat-icon emerald';
        }
    }

    function startQueuePolling() {
        if (pollInterval) clearInterval(pollInterval);
        
        pollInterval = setInterval(() => {
            if (ws !== null) return; // WS is active, skip polling
            
            documents.forEach(doc => {
                if (doc.status === 'PENDING' || doc.status === 'PROCESSING') {
                    activePollIds.add(doc.id);
                }
            });

            if (activePollIds.size > 0) {
                activePollIds.forEach(id => {
                    fetchDocumentDetails(id, true);
                });
            }
        }, 2000);
    }

    function debounce(func, wait) {
        let timeout;
        return function(...args) {
            clearTimeout(timeout);
            timeout = setTimeout(() => func.apply(this, args), wait);
        };
    }

    function escapeHTML(str) {
        return str
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;')
            .replace(/'/g, '&#039;');
    }

    function escapeAttr(str) {
        return str.replace(/"/g, '&quot;');
    }
});
