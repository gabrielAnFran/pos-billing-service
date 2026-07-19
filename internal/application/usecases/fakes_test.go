package usecases

import (
	"context"
	"sync"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
)

type fakeBudgetRepo struct {
	mu           sync.Mutex
	budgets      map[uuid.UUID]*entities.Budget
	publishedEvs []messaging.Event
}

func newFakeBudgetRepo() *fakeBudgetRepo {
	return &fakeBudgetRepo{budgets: map[uuid.UUID]*entities.Budget{}}
}

func (r *fakeBudgetRepo) Save(_ context.Context, b *entities.Budget, ev *messaging.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *b
	r.budgets[b.ID] = &cp
	if ev != nil {
		r.publishedEvs = append(r.publishedEvs, *ev)
	}
	return nil
}

func (r *fakeBudgetRepo) FindByID(_ context.Context, id uuid.UUID) (*entities.Budget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.budgets[id]
	if !ok {
		return nil, repositories.ErrNotFound
	}
	cp := *b
	return &cp, nil
}

type fakePaymentRepo struct {
	mu           sync.Mutex
	payments     map[uuid.UUID]*entities.Payment
	publishedEvs []messaging.Event
}

func newFakePaymentRepo() *fakePaymentRepo {
	return &fakePaymentRepo{payments: map[uuid.UUID]*entities.Payment{}}
}

func (r *fakePaymentRepo) Save(_ context.Context, p *entities.Payment, ev *messaging.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *p
	r.payments[p.ID] = &cp
	if ev != nil {
		r.publishedEvs = append(r.publishedEvs, *ev)
	}
	return nil
}

func (r *fakePaymentRepo) FindByID(_ context.Context, id uuid.UUID) (*entities.Payment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.payments[id]
	if !ok {
		return nil, repositories.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (r *fakePaymentRepo) FindByPreferenceID(_ context.Context, preferenceID string) (*entities.Payment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.payments {
		if p.MPPreferenceID == preferenceID {
			cp := *p
			return &cp, nil
		}
	}
	return nil, repositories.ErrNotFound
}

type fakeProcessedRepo struct {
	mu        sync.Mutex
	processed map[uuid.UUID]bool
}

func newFakeProcessedRepo() *fakeProcessedRepo {
	return &fakeProcessedRepo{processed: map[uuid.UUID]bool{}}
}

func (r *fakeProcessedRepo) IsProcessed(_ context.Context, id uuid.UUID) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.processed[id], nil
}

func (r *fakeProcessedRepo) MarkProcessed(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.processed[id] = true
	return nil
}

type fakeMPClient struct {
	mu               sync.Mutex
	preferenceID     string
	createErr        error
	refundErr        error
	getPaymentStatus string
	getPaymentExtRef string
	getPaymentErr    error
	refundCalls      []string
	createCalls      int
}

func (c *fakeMPClient) CreatePreference(_ context.Context, budgetID uuid.UUID, amountCents int64) (string, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.createCalls++
	if c.createErr != nil {
		return "", "", c.createErr
	}
	id := c.preferenceID
	if id == "" {
		id = "pref-" + budgetID.String()
	}
	return id, "http://mp-mock:9999/checkout/" + id, nil
}

func (c *fakeMPClient) RefundPayment(_ context.Context, mpPaymentID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refundCalls = append(c.refundCalls, mpPaymentID)
	return c.refundErr
}

func (c *fakeMPClient) GetPayment(_ context.Context, mpPaymentID string) (string, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.getPaymentErr != nil {
		return "", "", c.getPaymentErr
	}
	return c.getPaymentStatus, c.getPaymentExtRef, nil
}
