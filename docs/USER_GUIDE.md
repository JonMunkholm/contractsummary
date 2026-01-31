# ContractSummary User Guide

## What Is ContractSummary?

ContractSummary is a desktop tool that helps revenue accountants analyze contracts for ASC 606 compliance. Instead of manually reading through lengthy agreements, you upload your PDFs and the tool uses AI to extract key information and flag potential issues.

**What it does:**
- Reads your contract documents (MSAs, SOWs, POs, amendments)
- Analyzes them against a 106-item ASC 606 checklist
- Highlights items that need your attention
- Lets you confirm or override AI findings
- Exports professional workpapers for your audit file

**What you'll need:**
- The ContractSummary application (provided by IT)
- Your contract PDFs
- About 5-10 minutes per agreement

**Important:** This tool assists your analysis—it doesn't replace professional judgment. Always verify AI findings against the source documents.

---

# For Users: How to Use ContractSummary

This section covers the day-to-day workflow. If you haven't set up the application yet, ask your IT team or see the [IT Setup Guide](#for-it-setup-and-configuration) at the end of this document.

## Getting Started

### 1. Launch the Application

Double-click the ContractSummary application. Your web browser will open automatically to the analysis interface.

> **Note:** If the browser doesn't open, go to http://localhost:8080 manually.

## Using ContractSummary

### Step 1: Upload Documents

![Upload Screen](screenshots/01-upload-screen.png)

1. Drag and drop PDF files onto the upload area, or click to browse
2. Upload all related documents for one agreement (MSA, SOW, POs, amendments)
3. The tool extracts text from each PDF automatically

**Supported formats:** PDF only (Claude can read both native text and scanned/image PDFs)

![Documents Uploaded](screenshots/02-documents-uploaded.png)

### Step 2: Analyze

![Analysis in Progress](screenshots/03-analysis-progress.png)

1. Click "Analyze Contracts"
2. Wait for the AI to process all documents against the template checklist
3. Analysis typically takes 2-4 minutes for the full 106-item checklist
   - Uses parallel processing (5 concurrent section batches)
   - Progress shows completed sections rather than individual items

### Step 3: Review Results

![Results Table](screenshots/04-results-table.png)

**Table View:**
- See all checklist items at a glance
- Filter by status (Pending, Confirmed, Overridden)
- Filter by confidence (High, Medium, Low)
- Filter by section
- Click any row to review in detail

**Detail View:**
- Left panel: Question, AI answer, confidence level, your review controls
- Right panel: PDF viewer showing the source document
- Click citations to jump to the relevant page

![Detail Review View](screenshots/05-detail-review.png)

### Step 4: Confirm or Override

For each checklist item:

1. **Confirm** - The AI's answer is correct, click "Confirm"
2. **Override** - The AI is wrong, click "Override" and enter your answer
3. **Add Notes** - Add any reviewer notes for audit trail

Use the navigation buttons at the top of the Detail View to move between items.

### Step 5: Add Contract Metadata (Optional)

Before exporting, you can add contract metadata that will appear in the Excel summary:

1. Click **"Contract Information"** to expand the metadata form
2. Fill in relevant fields:
   - **Contract Details**: Client name, contract type, title
   - **Key Dates**: Effective date, term start/end
   - **Financial**: Total contract value, currency
   - **Workflow**: Prepared by, reviewed by, dates
3. Click **"Save Metadata"** to save

This metadata appears in the Excel export header, creating a professional audit workpaper.

### Step 6: Export

Click export buttons in the Table View:

**Export Excel** - Professional 5-sheet workbook:
- **Document Inventory** - List of all uploaded documents with types and dates
- **Agreement Overview** - Customer, vendor, arrangement type, key terms extracted from analysis
- **ASC 606 Assessment** - 5-step model summary with status rollup per step
- **Checklist Details** - All 106 items with answers, confidence levels, citations, and notes
- **Flags & Open Items** - Overridden items and low-confidence items requiring attention

**Export Report** - Print-optimized HTML report following the ASC 606 5-step model:
- Documents Reviewed and Document Precedence
- Deal Header (customer, term, pricing, key terms)
- Step 1: Identify the Contract (Evidence, Price, Collectibility, Delivery)
- Step 2: Performance Obligations
- Step 3: Transaction Price
- Step 4: Allocate Transaction Price
- Step 5: Recognize Revenue
- Flagged Items / Open Questions
- Standardized result indicators: Found / Not found / Ambiguous / Flag / Review

**Tip:** Open the HTML report in your browser and use Print → Save as PDF for a polished PDF version.

![HTML Report Export](screenshots/06-html-report.png)

Exports include the currently applied filters. To export only flagged items, first filter by status, then export.

## Tips

### For Best Results

1. **Upload complete agreements** - Include all related documents (MSA, amendments, POs)
2. **Review low-confidence items first** - These are most likely to need correction
3. **Check citations** - Verify the AI's citations point to the correct source text

### Understanding Confidence Levels

- **High** - AI found clear, explicit language in the document
- **Medium** - Answer inferred from context or partial information
- **Low** - Uncertain, requires human verification

### Handling Multi-Document Agreements

When analyzing related documents:
1. Upload the MSA first
2. Add SOWs, POs, and amendments
3. The AI considers all documents together

## Troubleshooting

### "Analysis not available - No LLM provider configured"
- Check that config.json exists in the same directory as the binary
- Configure at least one provider:
  - **Anthropic API:** Set `anthropic_api_key` to your Anthropic API key
  - **OpenAI API:** Set `openai_api_key` to your OpenAI API key
  - **Vertex AI:** Set `vertex_project` and `credentials_file`
- For Vertex AI, also verify:
  - The service account has the "Vertex AI User" role
  - Vertex AI API and Claude model access are enabled in your project

### "Analysis not available - no template loaded"
- Ensure the templates folder exists with revenue-asc606.json
- Check the default_template name in config.json matches a file

### PDF not displaying
- Verify the PDF has text content (not just images)
- Try re-uploading the document
- Check browser console for errors
- For scanned documents, Claude's native PDF support handles text extraction automatically

### Slow analysis
- The full 106-item checklist analyzes 20 sections in parallel batches
- Typical analysis time: 2-4 minutes (depending on document size and API response times)
- Large documents (50+ pages) may take longer
- Check your internet connection
- Verify API quota hasn't been exceeded

## Data Privacy

- **No data persistence** - Documents and analysis are cleared when you click 'Start New Analysis' or restart the application
- **Local processing** - PDFs are processed on your machine
- **API calls** - Document text is sent to Vertex AI for analysis
- **No storage** - We don't store your documents or analysis results

## Getting Help

For issues or feature requests, contact your IT team or submit a ticket through the internal support portal.

---

# For IT: Setup and Configuration

This section is for IT administrators who need to install and configure ContractSummary for their team.

## Installation

### 1. Download

Download the binary for your platform:
- `contractsummary-darwin-arm64` - macOS (Apple Silicon)
- `contractsummary-darwin-amd64` - macOS (Intel)
- `contractsummary-linux-amd64` - Linux
- `contractsummary-windows-amd64.exe` - Windows

### 2. Create Configuration

Create a `config.json` file in the same directory as the binary:

```json
{
  "vertex_project": "YOUR_GCP_PROJECT_ID",
  "vertex_region": "us-east5",
  "credentials_file": "your-service-account-key.json",

  "anthropic_api_key": "",
  "openai_api_key": "",

  "model": "claude-sonnet-4-20250514",
  "vertex_model": "claude-sonnet-4@20250514",
  "openai_model": "gpt-4o",

  "default_template": "revenue-asc606",
  "max_upload_mb": 100,
  "max_pages_total": 500
}
```

### 3. Configure an LLM Provider

The app uses the first available provider (in order):

| Priority | Provider | Required Config | Best For |
|----------|----------|-----------------|----------|
| 1 | Vertex AI | `vertex_project` + `credentials_file` | Enterprise (billing via GCP) |
| 2 | Anthropic API | `anthropic_api_key` | Simple setup, pay-per-use |
| 3 | OpenAI API | `openai_api_key` | Alternative provider |

**Option A: Anthropic API (simplest)**

1. Get an API key from https://console.anthropic.com
2. Set `anthropic_api_key` in config.json

**Option B: OpenAI API**

1. Get an API key from https://platform.openai.com
2. Set `openai_api_key` in config.json

**Option C: Vertex AI (enterprise)**

1. Go to Google Cloud Console (https://console.cloud.google.com)
2. Enable the Vertex AI API
3. Enable Claude model access (Model Garden → Claude → Enable)
4. Create a service account:
   - Go to IAM & Admin → Service Accounts
   - Click "Create Service Account"
   - Name it (e.g., "contractsummary")
   - Grant the "Vertex AI User" role
   - Click the service account → Keys → Add Key → Create new key → JSON
   - Download the JSON key file
   - Place it in the same folder as the binary
   - Set `credentials_file` in config.json to the key filename

### 4. Deploy to Users

Provide users with:
- The application binary
- The configured `config.json`
- The credentials file (if using Vertex AI)
- The `templates/` folder with `revenue-asc606.json`

**Recommended folder structure for distribution:**

```
ContractSummary/
├── contractsummary.exe (or appropriate binary)
├── config.json
├── service-account-key.json (if using Vertex AI)
└── templates/
    └── revenue-asc606.json
```

### Port Configuration

By default, the application runs on port 8080. To use a different port, set the `PORT` environment variable before launching.

### Custom Templates

Teams can create custom analysis templates. See `docs/TEMPLATE_GUIDE.md` for the template format specification.
