# Template Guide

Templates define what ContractSummary extracts from contracts. This guide explains how to create and customize templates.

## Template Structure

Templates are JSON files stored in the `templates/` folder:

```json
{
  "name": "Template Name",
  "description": "What this template analyzes",
  "sections": [
    {
      "id": "section-1",
      "title": "Section Title",
      "items": [
        {
          "id": "item-1",
          "prompt": "What is the contract effective date?",
          "guidance": "Look for 'effective date', 'commencement date', or similar terms"
        }
      ]
    }
  ]
}
```

## Field Reference

### Template Level

| Field | Required | Description |
|-------|----------|-------------|
| `name` | Yes | Display name for the template |
| `description` | No | Brief description of the template's purpose |
| `sections` | Yes | Array of section objects |

### Section Level

| Field | Required | Description |
|-------|----------|-------------|
| `id` | Yes | Unique identifier (lowercase, hyphens allowed) |
| `title` | Yes | Section heading displayed to users |
| `items` | Yes | Array of checklist items |

### Item Level

| Field | Required | Description |
|-------|----------|-------------|
| `id` | Yes | Unique identifier within the template |
| `prompt` | Yes | The question to ask the AI about the contract |
| `guidance` | No | Hints for the AI on where to find the answer |

## Writing Effective Prompts

### Be Specific

**Good:**
```json
"prompt": "What is the total contract value in USD?"
```

**Avoid:**
```json
"prompt": "How much does it cost?"
```

### Ask One Thing at a Time

**Good:**
```json
{
  "prompt": "What is the payment frequency?",
  "guidance": "Monthly, quarterly, annually, or upon milestones"
},
{
  "prompt": "What are the payment terms?",
  "guidance": "Net 30, Net 60, due on receipt, etc."
}
```

**Avoid:**
```json
"prompt": "What are the payment terms and frequency?"
```

### Use Guidance for Context

The `guidance` field helps the AI understand:
- Where to look in the document
- What format to expect
- Common variations of the term

```json
{
  "prompt": "Is there an auto-renewal clause?",
  "guidance": "Look for 'automatic renewal', 'evergreen', or language about the contract continuing unless terminated"
}
```

## Example: ASC 606 Template

The default template covers ASC 606 revenue recognition:

```json
{
  "name": "ASC 606 Revenue Recognition",
  "description": "Checklist for ASC 606 contract analysis",
  "sections": [
    {
      "id": "contract-identification",
      "title": "Contract Identification (ASC 606-10-25-1)",
      "items": [
        {
          "id": "approval",
          "prompt": "Have all parties approved the contract?",
          "guidance": "Look for signatures, acceptance, or explicit approval"
        },
        {
          "id": "rights",
          "prompt": "Are each party's rights regarding goods/services identified?",
          "guidance": "Look for deliverables, scope of work, service descriptions"
        },
        {
          "id": "payment-terms",
          "prompt": "Are payment terms identified?",
          "guidance": "Look for pricing, payment schedule, invoicing terms"
        }
      ]
    },
    {
      "id": "performance-obligations",
      "title": "Performance Obligations (ASC 606-10-25-14)",
      "items": [
        {
          "id": "distinct-goods",
          "prompt": "What distinct goods or services are promised?",
          "guidance": "List each separately identifiable deliverable"
        }
      ]
    }
  ]
}
```

## Creating Custom Templates

### Step 1: Plan Your Checklist

Before writing JSON:
1. List all questions you need answered
2. Group related questions into sections
3. Write guidance notes for complex items

### Step 2: Create the JSON File

1. Copy an existing template as a starting point
2. Save as `templates/your-template-name.json`
3. Update the config.json to use your template:

```json
{
  "default_template": "your-template-name"
}
```

### Step 3: Test and Iterate

1. Run an analysis with a sample document
2. Review the results
3. Adjust prompts and guidance based on accuracy
4. Repeat until satisfied

## Template Examples

### Lease Accounting (ASC 842)

```json
{
  "name": "ASC 842 Lease Analysis",
  "sections": [
    {
      "id": "lease-identification",
      "title": "Lease Identification",
      "items": [
        {
          "id": "identified-asset",
          "prompt": "Is there an identified asset?",
          "guidance": "Specific asset, not substitutable by lessor"
        },
        {
          "id": "right-to-control",
          "prompt": "Does the lessee control the use of the asset?",
          "guidance": "Right to direct use, obtain substantially all benefits"
        }
      ]
    }
  ]
}
```

### Procurement Review

```json
{
  "name": "Procurement Review",
  "sections": [
    {
      "id": "vendor-terms",
      "title": "Vendor Terms",
      "items": [
        {
          "id": "liability-cap",
          "prompt": "What is the vendor's liability cap?",
          "guidance": "Look for limitation of liability, cap amount"
        },
        {
          "id": "indemnification",
          "prompt": "What indemnification does the vendor provide?",
          "guidance": "IP indemnity, third-party claims, breach"
        }
      ]
    }
  ]
}
```

## Best Practices

1. **Keep templates focused** - One template per use case
2. **Use consistent IDs** - Lowercase with hyphens
3. **Order sections logically** - Follow the natural flow of analysis
4. **Include guidance** - Better guidance = better AI answers
5. **Test with real documents** - Adjust based on actual results
6. **Version your templates** - Track changes over time

## Troubleshooting

### AI gives wrong answers
- Make prompts more specific
- Add guidance with keywords to look for
- Break complex questions into simpler ones

### Template not loading
- Validate JSON syntax (use a JSON validator)
- Check file is in templates/ folder
- Verify config.json has correct template name

### Missing fields in export
- Ensure all items have unique IDs
- Check section IDs don't conflict with item IDs
