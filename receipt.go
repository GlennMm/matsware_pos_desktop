package main

import (
	"fmt"
	"strings"
	"time"
)

// ReceiptData mirrors the TypeScript ReceiptData interface from matsware_admin.
type ReceiptData struct {
	InvoiceNumber  string        `json:"invoiceNumber"`
	SaleDate       string        `json:"saleDate"`
	Branch         BranchInfo    `json:"branch"`
	Customer       *CustomerInfo `json:"customer,omitempty"`
	Lines          []ReceiptLine `json:"lines"`
	Subtotal       float64       `json:"subtotal"`
	DiscountAmount float64       `json:"discountAmount"`
	TaxTotal       float64       `json:"taxTotal"`
	Total          float64       `json:"total"`
	Payments       []PaymentInfo `json:"payments"`
	Change         float64       `json:"change"`
	Footer         string        `json:"footer,omitempty"`
}

type BranchInfo struct {
	Name    string `json:"name"`
	Address string `json:"address,omitempty"`
	Phone   string `json:"phone,omitempty"`
}

type CustomerInfo struct {
	Name  string `json:"name"`
	Phone string `json:"phone,omitempty"`
}

type ReceiptLine struct {
	ProductName string  `json:"productName"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	LineTotal   float64 `json:"lineTotal"`
}

type PaymentInfo struct {
	Method    string  `json:"method"`
	Amount    float64 `json:"amount"`
	Reference string  `json:"reference,omitempty"`
}

const defaultReceiptWidth = 48 // 80mm thermal paper

// formatDate parses an ISO 8601 date string and returns a human-readable format.
func formatDate(iso string) string {
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, iso); err == nil {
			return t.Format("02 Jan 2006  15:04")
		}
	}
	return iso
}

// formatReceipt renders a ReceiptData struct as plain text sized for thermal paper.
func formatReceipt(data *ReceiptData, width int) string {
	if width <= 0 {
		width = defaultReceiptWidth
	}

	var b strings.Builder

	// ── Header ──────────────────────────────────────────────
	b.WriteString("\n")
	b.WriteString(centerText(strings.ToUpper(data.Branch.Name), width) + "\n")
	if data.Branch.Address != "" {
		b.WriteString(centerText(data.Branch.Address, width) + "\n")
	}
	if data.Branch.Phone != "" {
		b.WriteString(centerText("Tel: "+data.Branch.Phone, width) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(centerText("SALE RECEIPT", width) + "\n")
	b.WriteString(separatorLine(width, '=') + "\n")

	// ── Invoice / date / customer ───────────────────────────
	b.WriteString(leftRightRow("Invoice:", data.InvoiceNumber, width) + "\n")
	b.WriteString(leftRightRow("Date:", formatDate(data.SaleDate), width) + "\n")
	if data.Customer != nil && data.Customer.Name != "" {
		b.WriteString(leftRightRow("Customer:", data.Customer.Name, width) + "\n")
		if data.Customer.Phone != "" {
			b.WriteString(leftRightRow("Phone:", data.Customer.Phone, width) + "\n")
		}
	}
	b.WriteString(separatorLine(width, '-') + "\n")

	// ── Line items ──────────────────────────────────────────
	for _, line := range data.Lines {
		// Line 1: product name
		name := line.ProductName
		if len(name) > width {
			name = name[:width]
		}
		b.WriteString(name + "\n")

		// Line 2: qty x price (right-aligned total)
		detail := fmt.Sprintf("  %s x %s", formatQty(line.Quantity), formatMoney(line.UnitPrice))
		total := formatMoney(line.LineTotal)
		gap := width - len(detail) - len(total)
		if gap < 1 {
			gap = 1
		}
		b.WriteString(detail + strings.Repeat(" ", gap) + total + "\n")
	}
	b.WriteString(separatorLine(width, '-') + "\n")

	// ── Totals ──────────────────────────────────────────────
	b.WriteString(rightAlignedPair("Subtotal:", data.Subtotal, width) + "\n")
	if data.DiscountAmount != 0 {
		b.WriteString(rightAlignedPair("Discount:", -data.DiscountAmount, width) + "\n")
	}
	if data.TaxTotal != 0 {
		b.WriteString(rightAlignedPair("Tax:", data.TaxTotal, width) + "\n")
	}
	b.WriteString(separatorLine(width, '=') + "\n")
	b.WriteString(rightAlignedPair("TOTAL:", data.Total, width) + "\n")
	b.WriteString(separatorLine(width, '=') + "\n")

	// ── Payments ────────────────────────────────────────────
	b.WriteString("\n")
	for _, p := range data.Payments {
		label := p.Method
		if p.Reference != "" {
			label += " (" + p.Reference + ")"
		}
		b.WriteString(rightAlignedPair(label+":", p.Amount, width) + "\n")
	}
	if data.Change > 0 {
		b.WriteString(rightAlignedPair("Change:", data.Change, width) + "\n")
	}
	b.WriteString(separatorLine(width, '-') + "\n")

	// ── Footer ──────────────────────────────────────────────
	b.WriteString("\n")
	if data.Footer != "" {
		for _, line := range strings.Split(data.Footer, "\n") {
			b.WriteString(centerText(strings.TrimSpace(line), width) + "\n")
		}
	} else {
		b.WriteString(centerText("Thank you for your purchase!", width) + "\n")
	}
	b.WriteString("\n\n\n\n") // feed blank lines before cut

	return b.String()
}

// ── Helpers ─────────────────────────────────────────────────────────────────

func centerText(text string, width int) string {
	if len(text) >= width {
		return text[:width]
	}
	pad := (width - len(text)) / 2
	return strings.Repeat(" ", pad) + text
}

func separatorLine(width int, ch byte) string {
	return strings.Repeat(string(ch), width)
}

func formatMoney(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

func formatQty(v float64) string {
	if v == float64(int(v)) {
		return fmt.Sprintf("%d", int(v))
	}
	return fmt.Sprintf("%.2f", v)
}

// leftRightRow places a label on the left and a value on the right.
func leftRightRow(label, value string, width int) string {
	gap := width - len(label) - len(value)
	if gap < 1 {
		gap = 1
	}
	return label + strings.Repeat(" ", gap) + value
}

func rightAlignedPair(label string, amount float64, width int) string {
	val := formatMoney(amount)
	gap := width - len(label) - len(val)
	if gap < 1 {
		gap = 1
	}
	return label + strings.Repeat(" ", gap) + val
}

func padRight(s string, w int) string {
	if len(s) >= w {
		return s[:w]
	}
	return s + strings.Repeat(" ", w-len(s))
}

func padLeft(s string, w int) string {
	if len(s) >= w {
		return s[:w]
	}
	return strings.Repeat(" ", w-len(s)) + s
}
