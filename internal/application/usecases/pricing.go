package usecases

import (
	"hash/fnv"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/google/uuid"
)

// naivePricing is a placeholder pricing engine: a real shop would price
// parts/labor from the OS's service items. Here we derive one deterministic
// line item from a hash of the OS ID so tests are reproducible. A real
// pricing engine is out of scope for this challenge.
func naivePricing(osID uuid.UUID) []entities.BudgetItem {
	h := fnv.New32a()
	_, _ = h.Write(osID[:])
	// Keep the amount in a plausible R$100.00-R$600.00 range.
	amount := int64(10000 + (h.Sum32() % 50000))
	return []entities.BudgetItem{
		{Description: "Diagnóstico e reparo", AmountCents: amount},
	}
}
