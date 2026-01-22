# ContractSummary User Guide

A desktop tool for revenue accountants to analyze contracts against ASC 606 revenue recognition criteria.

## Quick Start

### 1. Download

Download the binary for your platform from the releases page:
- `contractsummary-darwin-arm64` - macOS (Apple Silicon)
- `contractsummary-darwin-amd64` - macOS (Intel)
- `contractsummary-linux-amd64` - Linux
- `contractsummary-windows-amd64.exe` - Windows

### 2. Configure

Create a `config.json` file in the same directory as the binary:

```json
{
  "api_key": "YOUR_VERTEX_AI_API_KEY",
  "default_template": "revenue-asc606",
  "output_folder": "./exports",
  "model": "gemini-1.5-pro"
}
```

**Getting an API Key:**
1. Go to Google Cloud Console
2. Enable the Vertex AI API
3. Create an API key with Vertex AI access
4. Copy the key to your config.json

### 3. Run

Double-click the binary or run from terminal:

```bash
./contractsummary
```

Your browser will open automatically to http://localhost:8080

## Workflow

### Step 1: Upload Documents

1. Drag and drop PDF files onto the upload area, or click to browse
2. Upload all related documents for one agreement (MSA, SOW, POs, amendments)
3. The tool extracts text from each PDF automatically

**Supported formats:** PDF only (scanned documents work if they have OCR text)

### Step 2: Analyze

1. Click "Analyze Contracts"
2. Wait for the AI to process all documents against the template checklist
3. Analysis typically takes 1-3 minutes depending on document length

### Step 3: Review Results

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

### Step 4: Confirm or Override

For each checklist item:

1. **Confirm** - The AI's answer is correct, click "Confirm"
2. **Override** - The AI is wrong, click "Override" and enter your answer
3. **Add Notes** - Add any reviewer notes for audit trail

Keyboard shortcuts in Detail View:
- `←` / `→` - Navigate between items
- `Escape` - Return to Table View

### Step 5: Export

Click export buttons in the Table View:
- **Export Excel** - Detailed spreadsheet with all items, answers, and notes
- **Export PDF** - Formatted report for stakeholders

## Tips

### For Best Results

1. **Upload complete agreements** - Include all related documents (MSA, amendments, POs)
2. **Use searchable PDFs** - Scanned documents need OCR text layer
3. **Review low-confidence items first** - These are most likely to need correction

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

### "Analysis not available - no API key configured"
- Check that config.json exists in the same directory as the binary
- Verify your API key is correct and has Vertex AI access

### "Analysis not available - no template loaded"
- Ensure the templates folder exists with revenue-asc606.json
- Check the default_template name in config.json matches a file

### PDF not displaying
- Verify the PDF has text content (not just images)
- Try re-uploading the document
- Check browser console for errors

### Slow analysis
- Large documents take longer to process
- Check your internet connection
- Verify API quota hasn't been exceeded

## Data Privacy

- **No data persistence** - Documents and analysis are cleared when you close the browser
- **Local processing** - PDFs are processed on your machine
- **API calls** - Document text is sent to Vertex AI for analysis
- **No storage** - We don't store your documents or analysis results

## Getting Help

For issues or feature requests, contact your IT team or submit a ticket through the internal support portal.
