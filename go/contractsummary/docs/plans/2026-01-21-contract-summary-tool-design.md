# ContractSummary Tool - Design Document

**Date:** 2026-01-21
**Status:** Approved for MVP
**Author:** Revenue Accounting Team

---

## 1. Overview

### Problem Statement

Revenue accountants manually review SaaS agreements, MSAs, POs, and related documents to extract information relevant to ASC 606 revenue recognition. This process is time-consuming, error-prone, and requires significant expertise to ensure all relevant items are identified.

### Solution

A self-contained desktop tool that:

1. Accepts multiple related PDF documents (one "agreement")
2. Uses LLM (Vertex AI) to extract and analyze against a configurable checklist
3. Presents results in a dual-view review interface (Table + Side-by-Side)
4. Allows editing/annotation before export
5. Exports to Excel and PDF

### Project Name

**ContractSummary** - A configurable contract analysis tool for accounting teams

---

## 2. Design Principles

| Principle | Description |
|-----------|-------------|
| **Single binary** | No installation, no dependencies, just run |
| **Configuration-driven** | Templates define what to extract, not code |
| **Team isolation** | Each team maintains their own config/templates |
| **Human-in-the-loop** | AI assists, accountant confirms |
| **No persistence** | Session-based only, no data saved between sessions |

---

## 3. MVP Scope

### In Scope

- Single user
- Local processing
- Manual PDF upload (drag-and-drop)
- Dual-view review interface (Table View + Detail View)
- Template selection in config file
- Export to Excel and PDF
- Unsaved work warning on close

### Out of Scope (Future)

- Multi-user / authentication
- Cloud deployment
- Email/Slack integrations
- Template picker in UI
- Persistent storage / session resume
- Multiple simultaneous agreements

---

## 4. Core Concepts

### Agreement

An "Agreement" is the unit of work - a collection of related documents that produce one contract summary.

```
Agreement (one deal)
├── MSA
├── SOW / PS Agreement
├── PO(s)
└── Amendment(s)
        │
        ▼
  ONE Contract Summary
```

### Template

A template defines what to extract. It's a JSON file containing sections and checklist items. Different teams can create different templates:

- `revenue-asc606.json` - Revenue recognition (ASC 606)
- `leases-asc842.json` - Lease accounting (ASC 842)
- `procurement.json` - Procurement review

### Team Isolation Model

Each team maintains their own folder:

```
📁 Revenue Accounting/
   ├── contractsummary.exe
   ├── config.json          ← Revenue team's API key
   └── templates/
       └── revenue-asc606.json

📁 Lease Accounting/
   ├── contractsummary.exe   ← Same binary
   ├── config.json          ← Lease team's API key
   └── templates/
       └── leases-asc842.json
```

Benefits:
- Billing tracked per team (separate API keys)
- Teams own their templates
- No conflicts between teams
- Independent rollout and iteration

---

## 5. Technology Stack

| Layer | Technology | Rationale |
|-------|------------|-----------|
| **Backend** | Go 1.24 | Single binary compilation, embed package, strong PDF libraries |
| **Frontend** | Vue 3 | Lightweight, good ecosystem, easy to embed |
| **PDF Parsing** | `pdfcpu` + `unipdf` | Native Go, no external dependencies |
| **LLM** | Vertex AI (Gemini 1.5 Pro) | Long context window (1M tokens), structured extraction |
| **Excel Export** | `excelize` | Native Go Excel generation |
| **PDF Export** | `go-pdf` or `maroto` | Native Go PDF generation |

---

## 6. Architecture

### High-Level Components

```
┌─────────────────────────────────────────────────────────────────┐
│                    contractsummary.exe                          │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐  │
│  │   Web Server    │  │   LLM Service   │  │  Export Service │  │
│  │   (embedded)    │  │  (Vertex AI)    │  │  (Excel/PDF)    │  │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘  │
│           │                    │                    │           │
│  ┌────────┴────────────────────┴────────────────────┴────────┐  │
│  │                      Core Engine                          │  │
│  │  • PDF Parser                                             │  │
│  │  • Template Loader                                        │  │
│  │  • Agreement Manager                                      │  │
│  │  • Review State Handler                                   │  │
│  └───────────────────────────────────────────────────────────┘  │
├─────────────────────────────────────────────────────────────────┤
│                    Embedded Frontend (SPA)                      │
│                    Vue 3 / HTML / CSS / JavaScript              │
└─────────────────────────────────────────────────────────────────┘
```

### File Structure

```
📁 contractsummary/
├── cmd/
│   └── contractsummary/
│       └── main.go              ← Entry point
├── internal/
│   ├── server/                  ← HTTP server & routes
│   ├── pdf/                     ← PDF text extraction
│   ├── llm/                     ← Vertex AI client
│   ├── template/                ← Template loading & validation
│   ├── agreement/               ← Agreement state management
│   └── export/                  ← Excel & PDF generation
├── frontend/
│   ├── src/                     ← Vue components
│   └── dist/                    ← Built assets (embedded)
├── templates/
│   └── revenue-asc606.json      ← Default template
└── config.example.json          ← Example config
```

---

## 7. Configuration

### config.json

```json
{
  "api_key": "YOUR_VERTEX_AI_API_KEY",
  "default_template": "revenue-asc606",
  "output_folder": "./exports",
  "model": "gemini-1.5-pro"
}
```

### Template Format (templates/revenue-asc606.json)

```json
{
  "name": "Revenue Recognition (ASC 606)",
  "description": "SaaS/MSA contract analysis for revenue accounting",
  "version": "1.0",
  "sections": [
    {
      "id": "contract_identification",
      "title": "1. Contract Identification (ASC 606-10-25-1)",
      "items": [
        {
          "id": "approval_commitment",
          "prompt": "Is there approval and commitment from all parties?",
          "guidance": "Look for signature blocks, effective date clauses",
          "output_type": "yes_no_na",
          "required": true
        },
        {
          "id": "payment_terms",
          "prompt": "What are the payment terms?",
          "guidance": "Extract due dates, frequency, methods",
          "output_type": "text_extraction",
          "required": true
        }
      ]
    }
  ]
}
```

---

## 8. Data Model

### Core Entities (In-Memory Only)

```
Agreement
├── id: string
├── name: string
├── created_at: timestamp
├── documents: Document[]
├── analysis: AnalysisResult
└── status: "processing" | "review" | "complete"

Document
├── id: string
├── filename: string
├── type: "MSA" | "SOW" | "PO" | "Amendment" | "Other"
├── extracted_text: string
└── page_count: number

AnalysisResult
├── template_used: string
├── sections: Section[]
└── completed_at: timestamp

Section
├── id: string
├── title: string
└── items: ChecklistItem[]

ChecklistItem
├── id: string
├── prompt: string
├── llm_answer: string
├── llm_confidence: "high" | "medium" | "low"
├── source_citation: Citation
├── user_status: "pending" | "confirmed" | "flagged" | "na"
├── user_notes: string
└── user_override: string

Citation
├── document_id: string
├── page_number: number
└── excerpt: string
```

---

## 9. User Interface

### Workflow

```
1. UPLOAD        2. PROCESS         3. REVIEW          4. EXPORT
────────         ─────────          ────────           ────────

Drag & Drop  ──▶  Extract   ──▶   Dual-View   ──▶   Excel + PDF
PDFs              + LLM           Review
                  Analyze
```

### Dual-View Review Interface

**Tab 1: Table View** - Scan, filter, triage

```
┌─────────────────────────────────────────────────────────────────────────┐
│  [Filter: All ▼]  [Section: All ▼]  [Status: Flagged ▼]  🔍 Search...  │
├─────────────────────────────────────────────────────────────────────────┤
│  Section          │ Item              │ Answer       │ Source │ Status │
│  ─────────────────┼───────────────────┼──────────────┼────────┼─────── │
│  1. Contract ID   │ Payment terms     │ Net 30       │ MSA:8  │ ⚠ Flag │
│  3. Trans. Price  │ Variable consid.  │ Usage-based  │ SOW:6  │ ⚠ Flag │
└─────────────────────────────────────────────────────────────────────────┘
```

**Tab 2: Detail View** - Side-by-side deep dive

```
┌────────────────────────────────┬────────────────────────────────────────┐
│         PDF VIEWER             │         CHECKLIST ITEM                 │
│                                │                                        │
│  [Page 8 of 45]                │  Item: Payment terms                   │
│                                │                                        │
│   4.2 Payment Terms            │  LLM Answer: "Net 30 from invoice"    │
│   All invoices are due         │                                        │
│   net thirty (30) days...      │  Status: ○ Pend  ○ Conf  ● Flag  ○ NA │
│                                │                                        │
│                                │  Notes: [____________________]        │
│                                │  Override: [__________________]       │
└────────────────────────────────┴────────────────────────────────────────┘
```

### Unsaved Work Warning

When user closes with unexported work:

```
┌─────────────────────────────────────────┐
│  ⚠️ Unsaved Work                        │
├─────────────────────────────────────────┤
│  You have a review in progress that     │
│  has not been exported.                 │
│                                         │
│  If you close now, all work will be     │
│  lost.                                  │
│                                         │
│      [Export First]  [Close Anyway]     │
└─────────────────────────────────────────┘
```

---

## 10. Export Formats

### Excel (.xlsx)

| Tab | Contents |
|-----|----------|
| Summary | Agreement name, date, documents, status counts |
| Checklist Detail | All items with answers, sources, status, notes, overrides |
| Flagged Items | Filtered view of flagged items only |
| Source Citations | Document, page, excerpt for each citation |

### PDF

| Page | Contents |
|------|----------|
| Cover | Title, agreement name, date, template used |
| Executive Summary | Document list, status chart, key findings |
| Section Details | Each section with items, answers, citations, notes |
| Appendix | Consolidated flagged items list |

---

## 11. Error Handling

### PDF Processing

| Scenario | Handling |
|----------|----------|
| Corrupted PDF | Display error, allow skip or re-upload |
| Scanned/image PDF | Attempt OCR, warn if poor quality |
| Password-protected | Prompt for password or skip |
| Empty/no text | Flag document, allow manual entry or skip |

### LLM / API

| Scenario | Handling |
|----------|----------|
| Invalid API key | Clear error message, link to config |
| Rate limited | Auto-retry with backoff |
| Timeout | Retry once, then manual retry option |
| Network offline | Detect before starting analysis |

### Analysis Quality

| Scenario | Handling |
|----------|----------|
| Can't find answer | Return "Not found" + low confidence flag |
| Low confidence | Auto-flag for human review |
| Conflicting info | Detect and flag, show both sources |

---

## 12. Data Persistence Policy

**No data persists between sessions.**

### What IS persisted (static config):
- `config.json` - API key, settings
- `templates/` - Checklist definitions

### What is NOT persisted:
- Uploaded PDFs
- Extracted text
- LLM analysis results
- Review status/notes/overrides
- Anything about a specific agreement

User must complete review and export in one session.

---

## 13. Implementation Roadmap

### Phase 1: Core Setup & PDF Processing

- Project scaffolding (Go + Vue)
- Config and template loader
- PDF text extraction
- Basic web server with embedded frontend
- Upload UI with drag-and-drop
- PDF viewer component

**Deliverable:** Upload PDFs, view them in browser

### Phase 2: LLM Integration & Analysis

- Vertex AI client with auth and error handling
- Prompt engineering for extraction
- Template processing and prompt generation
- Analysis orchestration with progress indicator

**Deliverable:** Analyze documents, get structured JSON results

### Phase 3: Review Interface

- Table View with sort/filter
- Detail View (side-by-side)
- Tab switching between views
- Citation linking (click → PDF page)
- Status controls, notes, override fields
- Unsaved work warning

**Deliverable:** Full review workflow functional

### Phase 4: Export

- Excel generation (multi-tab)
- PDF generation (formatted report)
- Export dialog with options
- Browser download handling

**Deliverable:** Export to Excel and/or PDF

### Phase 5: Polish & Testing

- All error handling implemented
- UI polish (loading states, responsiveness)
- Build pipeline for single binary
- Cross-platform builds (Windows, Mac, Linux)
- Template validation
- Manual end-to-end testing
- Documentation (README, examples)

**Deliverable:** Production-ready distributable binary

### Dependency Graph

```
Phase 1 ─────────────────┐
(PDF + UI foundation)    │
                         ├──▶ Phase 3 ──▶ Phase 4 ──▶ Phase 5
Phase 2 ─────────────────┘    (Review)    (Export)    (Polish)
(LLM analysis)
```

Phases 1 & 2 can be worked in parallel.

---

## 14. ASC 606 Revenue Recognition Checklist

The default template includes the following sections:

1. **Contract Identification** (ASC 606-10-25-1)
   - Approval and commitment
   - Party rights identified
   - Payment terms
   - Commercial substance
   - Collectibility
   - Contract type (written/oral/implied)
   - Effective date and term
   - Auto-renewal provisions
   - Contract combination

2. **Performance Obligation Identification** (ASC 606-10-25-14)
   - Distinct goods/services
   - Separately identifiable promises
   - Software licenses
   - Implementation services
   - Customization/configuration
   - Training, maintenance, support
   - Professional services
   - Hosting, data storage, API access
   - Series guidance applicability

3. **Transaction Price Determination** (ASC 606-10-32-2)
   - Fixed consideration
   - Variable consideration (volume discounts, usage-based, SLA credits, etc.)
   - Constraint on variable consideration
   - Estimation method
   - Significant financing component
   - Non-cash consideration
   - Consideration payable to customer

4. **Allocation to Performance Obligations** (ASC 606-10-32-28)
   - Standalone selling price (SSP)
   - SSP determination method
   - Discount allocation
   - Variable consideration allocation

5. **Revenue Recognition Timing** (ASC 606-10-25-23)
   - Point in time vs. over time
   - Over time criteria
   - Measurement method
   - Point in time indicators

6. **Licensing Considerations** (ASC 606-10-55-54)
   - License type (right to access vs. right to use)
   - On-premise vs. cloud/hosted
   - Perpetual vs. term
   - Sales/usage-based royalties

7. **Contract Modifications** (ASC 606-10-25-10)
   - Modification type
   - Amendment provisions
   - Scope and price changes

8. **Principal vs. Agent** (ASC 606-10-55-36)
   - Control determination
   - Principal indicators
   - Gross vs. net presentation

9. **Contract Costs** (ASC 340-40)
   - Costs to obtain
   - Costs to fulfill
   - Amortization period

10. **SaaS/MSA Specific Provisions**
    - Termination clauses
    - Warranty provisions
    - MFN clauses
    - Right of return
    - Material rights/options
    - Customer acceptance
    - Upfront fees
    - Minimum commitments
    - True-up provisions
    - Ramp deals

11. **Practical Considerations**
    - Related party transactions
    - Bill-and-hold arrangements
    - Repurchase agreements
    - Breakage

12. **Documentation & Disclosure**
    - Revenue disaggregation
    - Contract balances
    - Remaining performance obligations
    - Significant judgments

---

## 15. Open Questions / Future Considerations

- OCR quality for scanned documents - may need preprocessing
- Very long contracts (100+ pages) - chunking strategy TBD during implementation
- Future: User authentication for multi-user deployment
- Future: Integration with document management systems
- Future: Audit trail and sign-off workflow

---

## Approval

- [ ] Design reviewed and approved
- [ ] Ready to proceed with implementation

