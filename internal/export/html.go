package export

import (
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/jonmunkholm/contractsummary/internal/agreement"
)

// HTMLExporter generates HTML reports from analysis results
type HTMLExporter struct{}

// NewHTMLExporter creates a new HTML exporter
func NewHTMLExporter() *HTMLExporter {
	return &HTMLExporter{}
}

// Export generates an HTML report from analysis results
func (h *HTMLExporter) Export(result *agreement.AnalysisResult, docs []agreement.Document) ([]byte, error) {
	return h.ExportFiltered(result, docs, ExportFilter{})
}

// ExportFiltered generates an HTML report with optional filtering
func (h *HTMLExporter) ExportFiltered(result *agreement.AnalysisResult, docs []agreement.Document, filter ExportFilter) ([]byte, error) {
	meta := result.Metadata
	if meta == nil {
		meta = &agreement.ContractMetadata{}
	}

	var sb strings.Builder

	// Write HTML header
	h.writeHeader(&sb, meta)

	// Meta info
	h.writeMetaInfo(&sb, meta, result)

	// Documents Reviewed
	h.writeDocumentsReviewed(&sb, docs)

	// Document Precedence
	h.writeDocumentPrecedence(&sb, result)

	// Deal Header
	h.writeDealHeader(&sb, result, meta)

	// STEP 1 - Identify the Contract
	h.writeStep1(&sb, result)

	// STEP 2 - Performance Obligations
	h.writeStep2(&sb, result)

	// STEP 3 - Transaction Price
	h.writeStep3(&sb, result)

	// STEP 4 - Allocate Transaction Price
	h.writeStep4(&sb, result)

	// STEP 5 - Recognize Revenue
	h.writeStep5(&sb, result)

	// Flagged Items / Open Questions
	h.writeFlaggedItems(&sb, result)

	// Preparer Notes (if any)
	h.writeNotes(&sb, meta)

	// Footer
	h.writeFooter(&sb)

	return []byte(sb.String()), nil
}

func (h *HTMLExporter) writeHeader(sb *strings.Builder, meta *agreement.ContractMetadata) {
	agreementName := meta.ContractTitle
	if agreementName == "" {
		agreementName = meta.ClientName
	}
	if agreementName == "" {
		agreementName = "Contract Analysis"
	}

	sb.WriteString(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Contract Summary — ` + html.EscapeString(agreementName) + `</title>
  <style>
    :root {
      --text: #111;
      --muted: #555;
      --border: #c9c9c9;
      --header: #1f2937;
      --headerText: #ffffff;
      --section: #0f172a;
      --sectionText: #ffffff;
      --bg: #ffffff;
    }
    html, body { background: var(--bg); color: var(--text); font-family: Arial, Helvetica, sans-serif; }
    body { margin: 24px; }
    h1 { font-size: 18px; margin: 0 0 10px 0; }
    .meta { font-size: 12px; color: var(--muted); margin-bottom: 14px; }
    .bar { background: var(--section); color: var(--sectionText); padding: 8px 10px; font-weight: 700; margin: 18px 0 8px; }
    .subbar { background: var(--header); color: var(--headerText); padding: 6px 10px; font-weight: 700; margin: 12px 0 6px; font-size: 13px; }
    table { width: 100%; border-collapse: collapse; font-size: 12px; margin-bottom: 8px; }
    th, td { border: 1px solid var(--border); padding: 6px 8px; vertical-align: top; text-align: left; }
    th { background: #f3f4f6; }
    .small { font-size: 11px; color: var(--muted); }
    .cite { font-size: 11px; color: #111827; }
    .status { font-weight: 700; }
    .status-found { color: #065f46; }
    .status-notfound { color: #6b7280; }
    .status-flag { color: #9a3412; }
    .status-conflict { color: #b91c1c; }
    .status-amb { color: #1d4ed8; }
    .status-review { color: #7c3aed; }
    ul { margin: 6px 0 0 18px; padding: 0; }
    li { margin: 4px 0; }
    .pagebreak { page-break-before: always; }
    .disclaimer { margin-top: 30px; padding: 12px; background: #f9fafb; border: 1px solid #e5e7eb; font-size: 11px; color: #6b7280; }
    @media print {
      body { margin: 12mm; }
      a { color: inherit; text-decoration: none; }
      .pagebreak { page-break-before: always; }
    }
  </style>
</head>
<body>
`)
}

func (h *HTMLExporter) writeMetaInfo(sb *strings.Builder, meta *agreement.ContractMetadata, result *agreement.AnalysisResult) {
	agreementName := meta.ContractTitle
	if agreementName == "" && meta.ClientName != "" {
		agreementName = meta.ClientName + " Agreement"
	}
	if agreementName == "" {
		agreementName = "Contract Analysis"
	}

	preparedDate := meta.PreparedDate
	if preparedDate == "" {
		preparedDate = time.Now().Format("January 2, 2006")
	}

	preparer := meta.PreparedBy
	if preparer == "" {
		preparer = "ContractSummary"
	}

	sb.WriteString(`
  <h1>CONTRACT SUMMARY — GAAP Revenue (ASC 606)</h1>
  <div class="meta">
    Agreement: <strong>` + html.EscapeString(agreementName) + `</strong><br/>
    Prepared: <strong>` + html.EscapeString(preparedDate) + `</strong> by <strong>` + html.EscapeString(preparer) + `</strong><br/>`)

	// Add reviewed by info if present
	if meta.ReviewedBy != "" {
		sb.WriteString(`
    Reviewed: <strong>` + html.EscapeString(meta.ReviewedDate) + `</strong> by <strong>` + html.EscapeString(meta.ReviewedBy) + `</strong><br/>`)
	}

	sb.WriteString(`
    Template: <strong>` + html.EscapeString(result.TemplateUsed) + `</strong>
  </div>
`)
}

func (h *HTMLExporter) writeDocumentsReviewed(sb *strings.Builder, docs []agreement.Document) {
	sb.WriteString(`
  <div class="bar">Documents Reviewed</div>
  <ul>
`)
	for _, doc := range docs {
		sb.WriteString(`    <li>` + html.EscapeString(doc.Filename))
		if doc.PageCount > 0 {
			sb.WriteString(fmt.Sprintf(` <span class="small">(%d pages)</span>`, doc.PageCount))
		}
		sb.WriteString(`</li>
`)
	}
	sb.WriteString(`  </ul>
`)
}

func (h *HTMLExporter) writeDocumentPrecedence(sb *strings.Builder, result *agreement.AnalysisResult) {
	precedenceFound := "Not found"
	controllingDocs := "—"
	citation := "—"

	section0 := findSection(result.Sections, "section-0")
	if section0 != nil {
		if item := findItem(section0.Items, "0-3-document-precedence"); item != nil && item.LLMAnswer != "" {
			if strings.Contains(strings.ToLower(item.LLMAnswer), "no ") || strings.Contains(strings.ToLower(item.LLMAnswer), "not found") {
				precedenceFound = "No"
			} else {
				precedenceFound = "Yes"
				controllingDocs = truncateText(item.LLMAnswer, 200)
			}
			citation = formatHTMLCitation(item)
		}
	}

	sb.WriteString(`
  <div class="bar">Document Precedence Used</div>
  <table>
    <tr>
      <th style="width: 25%;">Precedence Clause Found?</th>
      <td>` + precedenceFound + `</td>
    </tr>
    <tr>
      <th>Controlling Document(s)</th>
      <td>` + html.EscapeString(controllingDocs) + `</td>
    </tr>
    <tr>
      <th>Support / Citation</th>
      <td class="cite">` + citation + `</td>
    </tr>
  </table>
`)
}

func (h *HTMLExporter) writeDealHeader(sb *strings.Builder, result *agreement.AnalysisResult, meta *agreement.ContractMetadata) {
	sb.WriteString(`
  <div class="bar">Deal Header</div>
  <table>
    <thead>
      <tr>
        <th style="width: 22%;">Field</th>
        <th style="width: 20%;">Value</th>
        <th style="width: 28%;">Support Summary</th>
        <th style="width: 30%;">Citation(s)</th>
      </tr>
    </thead>
    <tbody>
`)

	// Build deal header rows from metadata and analysis
	// Format TCV with currency if available
	tcvValue := valueOrDash(meta.TotalValue)
	if meta.TotalValue != "" && meta.Currency != "" {
		tcvValue = fmt.Sprintf("%s %s", meta.Currency, meta.TotalValue)
	}

	dealFields := []struct {
		field     string
		value     string
		support   string
		citation  string
		sectionID string
		itemID    string
	}{
		{"Customer", meta.ClientName, "", "", "", ""},
		{"Contract Type", meta.ContractType, "", "", "", ""},
		{"Effective Date", meta.EffectiveDate, "", "", "", ""},
		{"Promised goods and services", "", "", "", "section-3", "3-1-software"},
		{"Contractual term", "", "", "", "section-2", "2-1-term"},
		{"Term dates", fmt.Sprintf("%s — %s", valueOrDash(meta.TermStart), valueOrDash(meta.TermEnd)), "", "", "", ""},
		{"Total Contract Value (TCV)", tcvValue, "", "", "", ""},
		{"Renewal terms", "", "", "", "section-2", "2-2-renewal"},
		{"Termination rights", "", "", "", "section-2", "2-3-termination"},
		{"Payment terms", "", "", "", "section-1", "1-3-payment-terms"},
	}

	// Populate from analysis
	for i := range dealFields {
		df := &dealFields[i]
		if df.sectionID != "" && df.itemID != "" {
			if section := findSection(result.Sections, df.sectionID); section != nil {
				if item := findItem(section.Items, df.itemID); item != nil && item.LLMAnswer != "" {
					if df.value == "" {
						df.value = truncateText(item.LLMAnswer, 100)
					}
					df.support = truncateText(item.LLMAnswer, 150)
					df.citation = formatHTMLCitation(item)
				}
			}
		}
	}

	for _, df := range dealFields {
		sb.WriteString(`      <tr>
        <td>` + html.EscapeString(df.field) + `</td>
        <td>` + html.EscapeString(valueOrDash(df.value)) + `</td>
        <td>` + html.EscapeString(df.support) + `</td>
        <td class="cite">` + df.citation + `</td>
      </tr>
`)
	}

	sb.WriteString(`    </tbody>
  </table>
`)

	// Additional findings from section-0 overview
	section0 := findSection(result.Sections, "section-0")
	if section0 != nil {
		if overview := findItem(section0.Items, "0-4-agreement-overview"); overview != nil && overview.LLMAnswer != "" {
			sb.WriteString(`
  <div class="subbar">Additional Findings (Deal Header)</div>
  <ul>
    <li>` + html.EscapeString(truncateText(overview.LLMAnswer, 500)) + `</li>
  </ul>
`)
		}
	}
}

func (h *HTMLExporter) writeStep1(sb *strings.Builder, result *agreement.AnalysisResult) {
	sb.WriteString(`
  <div class="pagebreak"></div>
  <div class="bar">STEP 1 — Identify the Contract with the Customer</div>
`)

	// A) Evidence of Arrangement
	sb.WriteString(`
  <div class="subbar">A) Evidence of Arrangement</div>
  <table>
    <thead>
      <tr>
        <th style="width: 28%;">Revenue Check</th>
        <th style="width: 12%;">Result</th>
        <th style="width: 30%;">Support Summary</th>
        <th style="width: 30%;">Citation(s)</th>
      </tr>
    </thead>
    <tbody>
`)

	// Map our items to Evidence checks
	evidenceChecks := []struct {
		check     string
		sectionID string
		itemID    string
	}{
		{"Contract approval / Evidence of arrangement", "section-1", "1-1-approval"},
		{"Parties committed to obligations", "section-1", "1-2-commitment"},
		{"Commercial substance", "section-1", "1-4-commercial-substance"},
	}

	for _, ec := range evidenceChecks {
		h.writeCheckRow(sb, ec.check, ec.sectionID, ec.itemID, result)
	}
	sb.WriteString(`    </tbody>
  </table>
`)

	// B) Price is Fixed or Determinable
	sb.WriteString(`
  <div class="subbar">B) Price is Fixed or Determinable</div>
  <table>
    <thead><tr><th style="width: 28%;">Revenue Check</th><th style="width: 12%;">Result</th><th style="width: 30%;">Support Summary</th><th style="width: 30%;">Citation(s)</th></tr></thead>
    <tbody>
`)
	priceChecks := []struct {
		check     string
		sectionID string
		itemID    string
	}{
		{"Fixed consideration identified", "section-4", "4-1-fixed"},
		{"Payment terms identified", "section-1", "1-3-payment-terms"},
		{"Variable consideration (volume/usage)", "section-4", "4-2-variable-volume"},
		{"Variable consideration (performance)", "section-4", "4-3-variable-performance"},
	}
	for _, pc := range priceChecks {
		h.writeCheckRow(sb, pc.check, pc.sectionID, pc.itemID, result)
	}
	sb.WriteString(`    </tbody>
  </table>
`)

	// C) Collectibility
	sb.WriteString(`
  <div class="subbar">C) Collectibility</div>
  <table>
    <thead><tr><th style="width: 28%;">Revenue Check</th><th style="width: 12%;">Result</th><th style="width: 30%;">Support Summary</th><th style="width: 30%;">Citation(s)</th></tr></thead>
    <tbody>
`)
	h.writeCheckRow(sb, "Collectibility probable", "section-1", "1-5-collectibility", result)
	sb.WriteString(`    </tbody>
  </table>
`)

	// D) Delivery & Acceptance
	sb.WriteString(`
  <div class="subbar">D) Delivery & Acceptance</div>
  <table>
    <thead><tr><th style="width: 28%;">Revenue Check</th><th style="width: 12%;">Result</th><th style="width: 30%;">Support Summary</th><th style="width: 30%;">Citation(s)</th></tr></thead>
    <tbody>
`)
	deliveryChecks := []struct {
		check     string
		sectionID string
		itemID    string
	}{
		{"Customer acceptance criteria", "section-6", "6-6-acceptance"},
		{"Point-in-time transfer indicators", "section-6", "6-5-point-in-time"},
	}
	for _, dc := range deliveryChecks {
		h.writeCheckRow(sb, dc.check, dc.sectionID, dc.itemID, result)
	}
	sb.WriteString(`    </tbody>
  </table>
`)

	// Step 1 Additional Findings
	h.writeAdditionalFindings(sb, "Step 1", result, []string{"section-1", "section-2"})
}

func (h *HTMLExporter) writeStep2(sb *strings.Builder, result *agreement.AnalysisResult) {
	sb.WriteString(`
  <div class="pagebreak"></div>
  <div class="bar">STEP 2 — Identify Performance Obligations (Promised Goods & Services)</div>

  <table>
    <thead>
      <tr>
        <th style="width: 26%;">Promised good/service</th>
        <th style="width: 10%;">Distinct?</th>
        <th style="width: 16%;">Period satisfied</th>
        <th style="width: 18%;">Recognition pattern</th>
        <th style="width: 30%;">Support + Citation(s)</th>
      </tr>
    </thead>
    <tbody>
`)

	section3 := findSection(result.Sections, "section-3")
	if section3 != nil {
		// Key items that identify performance obligations
		poItems := []string{"3-1-software", "3-2-services", "3-3-implementation", "3-4-support", "3-5-training", "3-6-hosting"}
		foundAny := false

		for _, itemID := range poItems {
			if item := findItem(section3.Items, itemID); item != nil && item.LLMAnswer != "" && !isNegativeAnswer(item.LLMAnswer) {
				foundAny = true
				distinct := "Review"
				period := "—"
				pattern := "—"

				// Try to determine from other items
				if distinctItem := findItem(section3.Items, "3-8-distinct-analysis"); distinctItem != nil && distinctItem.LLMAnswer != "" {
					if strings.Contains(strings.ToLower(distinctItem.LLMAnswer), "distinct") {
						distinct = "Yes"
					}
				}

				// Determine recognition pattern from section-6
				section6 := findSection(result.Sections, "section-6")
				if section6 != nil {
					if otItem := findItem(section6.Items, "6-1-over-time-criteria"); otItem != nil && otItem.LLMAnswer != "" {
						if strings.Contains(strings.ToLower(otItem.LLMAnswer), "over time") {
							pattern = "Over time (ratable)"
						} else {
							pattern = "Point in time"
						}
					}
				}

				sb.WriteString(`      <tr>
        <td>` + html.EscapeString(truncateText(item.LLMAnswer, 80)) + `</td>
        <td>` + distinct + `</td>
        <td>` + period + `</td>
        <td>` + pattern + `</td>
        <td class="cite">` + formatHTMLCitation(item) + `</td>
      </tr>
`)
			}
		}

		if !foundAny {
			sb.WriteString(`      <tr><td colspan="5" class="small">No specific performance obligations identified — review section-3 analysis</td></tr>
`)
		}
	}

	sb.WriteString(`    </tbody>
  </table>
`)

	h.writeAdditionalFindings(sb, "Step 2", result, []string{"section-3"})
}

func (h *HTMLExporter) writeStep3(sb *strings.Builder, result *agreement.AnalysisResult) {
	sb.WriteString(`
  <div class="pagebreak"></div>
  <div class="bar">STEP 3 — Determine the Transaction Price</div>

  <table>
    <thead>
      <tr>
        <th style="width: 28%;">Component</th>
        <th style="width: 15%;">Type</th>
        <th style="width: 27%;">Details</th>
        <th style="width: 30%;">Support + Citation(s)</th>
      </tr>
    </thead>
    <tbody>
`)

	section4 := findSection(result.Sections, "section-4")
	if section4 != nil {
		priceItems := []struct {
			id       string
			label    string
			priceTyp string
		}{
			{"4-1-fixed", "Fixed consideration", "Fixed"},
			{"4-2-variable-volume", "Volume/usage-based", "Variable"},
			{"4-3-variable-performance", "Performance-based", "Variable"},
			{"4-4-noncash", "Non-cash consideration", "Other"},
			{"4-6-financing", "Significant financing component", "Adjustment"},
		}

		foundAny := false
		for _, pi := range priceItems {
			if item := findItem(section4.Items, pi.id); item != nil && item.LLMAnswer != "" && !isNegativeAnswer(item.LLMAnswer) {
				foundAny = true
				sb.WriteString(`      <tr>
        <td>` + html.EscapeString(pi.label) + `</td>
        <td>` + pi.priceTyp + `</td>
        <td>` + html.EscapeString(truncateText(item.LLMAnswer, 150)) + `</td>
        <td class="cite">` + formatHTMLCitation(item) + `</td>
      </tr>
`)
			}
		}

		if !foundAny {
			sb.WriteString(`      <tr><td colspan="4" class="small">No transaction price components identified — review section-4 analysis</td></tr>
`)
		}
	}

	sb.WriteString(`    </tbody>
  </table>
`)

	// Variable Consideration subsection
	section4 = findSection(result.Sections, "section-4")
	if section4 != nil {
		if constraint := findItem(section4.Items, "4-5-constraint"); constraint != nil && constraint.LLMAnswer != "" {
			sb.WriteString(`
  <div class="subbar">Variable Consideration Constraint</div>
  <ul>
    <li>` + html.EscapeString(truncateText(constraint.LLMAnswer, 300)) + ` <span class="cite">` + formatHTMLCitation(constraint) + `</span></li>
  </ul>
`)
		}
	}
}

func (h *HTMLExporter) writeStep4(sb *strings.Builder, result *agreement.AnalysisResult) {
	sb.WriteString(`
  <div class="pagebreak"></div>
  <div class="bar">STEP 4 — Allocate the Transaction Price</div>

  <table>
    <thead>
      <tr>
        <th style="width: 28%;">Allocation Topic</th>
        <th style="width: 15%;">Status</th>
        <th style="width: 27%;">Details</th>
        <th style="width: 30%;">Notes + Support</th>
      </tr>
    </thead>
    <tbody>
`)

	section5 := findSection(result.Sections, "section-5")
	if section5 != nil {
		allocItems := []struct {
			id    string
			label string
		}{
			{"5-1-ssp", "SSP determination required"},
			{"5-2-ssp-estimation", "SSP estimation approach"},
			{"5-3-discount-allocation", "Discount allocation"},
			{"5-4-variable-allocation", "Variable consideration allocation"},
		}

		for _, ai := range allocItems {
			if item := findItem(section5.Items, ai.id); item != nil {
				status := getResultStatus(item)
				details := ""
				if item.LLMAnswer != "" {
					details = truncateText(item.LLMAnswer, 150)
				}
				sb.WriteString(`      <tr>
        <td>` + html.EscapeString(ai.label) + `</td>
        <td class="status ` + status.class + `">` + status.text + `</td>
        <td>` + html.EscapeString(details) + `</td>
        <td class="cite">` + formatHTMLCitation(item) + `</td>
      </tr>
`)
			}
		}
	} else {
		sb.WriteString(`      <tr><td colspan="4" class="small">Allocation analysis not available — requires SSP policy input</td></tr>
`)
	}

	sb.WriteString(`    </tbody>
  </table>
`)

	h.writeAdditionalFindings(sb, "Step 4", result, []string{"section-5"})
}

func (h *HTMLExporter) writeStep5(sb *strings.Builder, result *agreement.AnalysisResult) {
	sb.WriteString(`
  <div class="pagebreak"></div>
  <div class="bar">STEP 5 — Recognize Revenue When or as Performance Obligations are Satisfied</div>

  <table>
    <thead>
      <tr>
        <th style="width: 28%;">Recognition Topic</th>
        <th style="width: 15%;">Result</th>
        <th style="width: 27%;">Details</th>
        <th style="width: 30%;">Basis + Citation(s)</th>
      </tr>
    </thead>
    <tbody>
`)

	section6 := findSection(result.Sections, "section-6")
	if section6 != nil {
		recogItems := []struct {
			id    string
			label string
		}{
			{"6-1-over-time-criteria", "Over-time criteria met?"},
			{"6-2-control-transfer", "Control transfer analysis"},
			{"6-3-input-output", "Input vs output method"},
			{"6-4-progress-measure", "Progress measurement"},
			{"6-5-point-in-time", "Point-in-time indicators"},
		}

		for _, ri := range recogItems {
			if item := findItem(section6.Items, ri.id); item != nil {
				status := getResultStatus(item)
				details := ""
				if item.LLMAnswer != "" {
					details = truncateText(item.LLMAnswer, 150)
				}
				sb.WriteString(`      <tr>
        <td>` + html.EscapeString(ri.label) + `</td>
        <td class="status ` + status.class + `">` + status.text + `</td>
        <td>` + html.EscapeString(details) + `</td>
        <td class="cite">` + formatHTMLCitation(item) + `</td>
      </tr>
`)
			}
		}
	}

	sb.WriteString(`    </tbody>
  </table>
`)

	h.writeAdditionalFindings(sb, "Step 5", result, []string{"section-6"})
}

func (h *HTMLExporter) writeFlaggedItems(sb *strings.Builder, result *agreement.AnalysisResult) {
	sb.WriteString(`
  <div class="bar">Flagged Items / Open Questions</div>
  <table>
    <thead><tr><th style="width: 35%;">Issue</th><th style="width: 20%;">Why it matters</th><th style="width: 15%;">Status</th><th style="width: 30%;">Citations / Follow-up</th></tr></thead>
    <tbody>
`)

	flagCount := 0

	// Red flags from section-17
	section17 := findSection(result.Sections, "section-17")
	if section17 != nil {
		for _, item := range section17.Items {
			if item.LLMAnswer != "" && !isNegativeAnswer(item.LLMAnswer) {
				flagCount++
				sb.WriteString(`      <tr>
        <td>` + html.EscapeString(truncateText(item.LLMAnswer, 150)) + `</td>
        <td>` + html.EscapeString(item.Prompt) + `</td>
        <td class="status status-flag">Flag</td>
        <td class="cite">` + formatHTMLCitation(&item) + `</td>
      </tr>
`)
			}
		}
	}

	// User overrides/flags
	for _, section := range result.Sections {
		for _, item := range section.Items {
			if item.UserStatus == agreement.UserStatusOverridden || item.UserStatus == agreement.UserStatusFlagged {
				flagCount++
				sb.WriteString(`      <tr>
        <td>` + html.EscapeString(item.ID) + `: ` + html.EscapeString(truncateText(item.UserOverride, 100)) + `</td>
        <td>User override</td>
        <td class="status status-flag">Override</td>
        <td class="cite">` + html.EscapeString(item.UserNotes) + `</td>
      </tr>
`)
			}
		}
	}

	// Low confidence items
	for _, section := range result.Sections {
		for _, item := range section.Items {
			if item.LLMConfidence == agreement.ConfidenceLow && item.LLMAnswer != "" {
				flagCount++
				sb.WriteString(`      <tr>
        <td>` + html.EscapeString(item.ID) + `: ` + html.EscapeString(truncateText(item.LLMAnswer, 100)) + `</td>
        <td>Low confidence — requires review</td>
        <td class="status status-review">Review</td>
        <td class="cite">` + formatHTMLCitation(&item) + `</td>
      </tr>
`)
				if flagCount >= 20 {
					break // Limit to prevent overly long reports
				}
			}
		}
		if flagCount >= 20 {
			break
		}
	}

	if flagCount == 0 {
		sb.WriteString(`      <tr><td colspan="4" style="color: #065f46; font-weight: 600;">No flagged items identified</td></tr>
`)
	}

	sb.WriteString(`    </tbody>
  </table>
`)

	// Missing documents
	section0 := findSection(result.Sections, "section-0")
	if section0 != nil {
		if missing := findItem(section0.Items, "0-2-missing-documents"); missing != nil && missing.LLMAnswer != "" && !isNegativeAnswer(missing.LLMAnswer) {
			sb.WriteString(`
  <div class="subbar">Missing / Referenced Documents</div>
  <ul>
    <li>` + html.EscapeString(missing.LLMAnswer) + `</li>
  </ul>
`)
		}
	}
}

func (h *HTMLExporter) writeAdditionalFindings(sb *strings.Builder, stepName string, result *agreement.AnalysisResult, sectionIDs []string) {
	var findings []string

	for _, sectionID := range sectionIDs {
		section := findSection(result.Sections, sectionID)
		if section == nil {
			continue
		}
		for _, item := range section.Items {
			// Include items with user notes or overrides
			if item.UserNotes != "" {
				findings = append(findings, fmt.Sprintf("%s: %s", item.ID, item.UserNotes))
			}
			// Include medium confidence items that might need attention
			if item.LLMConfidence == agreement.ConfidenceMedium && item.LLMAnswer != "" && len(findings) < 5 {
				findings = append(findings, fmt.Sprintf("%s: %s", item.ID, truncateText(item.LLMAnswer, 100)))
			}
		}
	}

	if len(findings) > 0 {
		sb.WriteString(`
  <div class="subbar">` + stepName + ` — Additional Findings</div>
  <ul>
`)
		for _, f := range findings {
			if len(f) > 3 {
				sb.WriteString(`    <li>` + html.EscapeString(f) + `</li>
`)
			}
		}
		sb.WriteString(`  </ul>
`)
	}
}

func (h *HTMLExporter) writeCheckRow(sb *strings.Builder, check, sectionID, itemID string, result *agreement.AnalysisResult) {
	status := resultStatus{text: "Not found", class: "status-notfound"}
	support := "—"
	citation := "—"

	if section := findSection(result.Sections, sectionID); section != nil {
		if item := findItem(section.Items, itemID); item != nil {
			status = getResultStatus(item)
			if item.LLMAnswer != "" {
				support = truncateText(item.LLMAnswer, 150)
			}
			citation = formatHTMLCitation(item)
		}
	}

	sb.WriteString(`      <tr>
        <td>` + html.EscapeString(check) + `</td>
        <td class="status ` + status.class + `">` + status.text + `</td>
        <td>` + html.EscapeString(support) + `</td>
        <td class="cite">` + citation + `</td>
      </tr>
`)
}

func (h *HTMLExporter) writeNotes(sb *strings.Builder, meta *agreement.ContractMetadata) {
	if meta.Notes == "" {
		return
	}

	sb.WriteString(`
  <div class="bar">Preparer Notes</div>
  <div style="padding: 10px; background: #f9fafb; border: 1px solid #e5e7eb; margin-bottom: 20px;">
    ` + html.EscapeString(meta.Notes) + `
  </div>
`)
}

func (h *HTMLExporter) writeFooter(sb *strings.Builder) {
	sb.WriteString(`
  <div class="disclaimer">
    <strong>Disclaimer:</strong> This summary is prepared for revenue accounting purposes under US GAAP (ASC 606).
    It is not legal advice. All conclusions require human review and approval by qualified accounting personnel.
    Generated by ContractSummary on ` + time.Now().Format("January 2, 2006 at 3:04 PM") + `.
  </div>

</body>
</html>
`)
}

// Helper types and functions

type resultStatus struct {
	text  string
	class string
}

func getResultStatus(item *agreement.AnalyzedItem) resultStatus {
	if item == nil || item.LLMAnswer == "" {
		return resultStatus{text: "Not found", class: "status-notfound"}
	}

	answer := strings.ToLower(item.LLMAnswer)

	// Check for negative answers
	if isNegativeAnswer(item.LLMAnswer) {
		return resultStatus{text: "Not found", class: "status-notfound"}
	}

	// Check confidence
	switch item.LLMConfidence {
	case agreement.ConfidenceHigh:
		return resultStatus{text: "Found", class: "status-found"}
	case agreement.ConfidenceMedium:
		if strings.Contains(answer, "ambiguous") || strings.Contains(answer, "unclear") {
			return resultStatus{text: "Ambiguous", class: "status-amb"}
		}
		return resultStatus{text: "Found", class: "status-found"}
	case agreement.ConfidenceLow:
		return resultStatus{text: "Review", class: "status-review"}
	}

	return resultStatus{text: "Found", class: "status-found"}
}

func isNegativeAnswer(answer string) bool {
	lower := strings.ToLower(answer)
	negatives := []string{
		"not found",
		"no ",
		"none",
		"n/a",
		"not applicable",
		"not identified",
		"not specified",
		"not mentioned",
		"no evidence",
		"not present",
	}
	for _, neg := range negatives {
		if strings.HasPrefix(lower, neg) || strings.Contains(lower, neg) {
			return true
		}
	}
	return false
}

func formatHTMLCitation(item *agreement.AnalyzedItem) string {
	if item == nil || item.Citation == nil {
		return "—"
	}

	cite := fmt.Sprintf("[Page %d]", item.Citation.PageNumber)
	if item.Citation.DocumentID != "" {
		cite = fmt.Sprintf("[%s p.%d]", item.Citation.DocumentID, item.Citation.PageNumber)
	}
	if item.Citation.Excerpt != "" {
		excerpt := truncateText(item.Citation.Excerpt, 60)
		cite += fmt.Sprintf(` "%s"`, html.EscapeString(excerpt))
	}
	return cite
}

func valueOrDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
