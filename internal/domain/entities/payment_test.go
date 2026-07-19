package entities

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestPayment() *Payment {
	return NewPayment(uuid.New(), 5000, "pref-123")
}

func TestNewPayment(t *testing.T) {
	p := newTestPayment()
	assert.Equal(t, PaymentPending, p.Status)
	assert.Equal(t, "pref-123", p.MPPreferenceID)
}

func TestPayment_Confirm_FromPending(t *testing.T) {
	p := newTestPayment()
	require.NoError(t, p.Confirm("mp-1"))
	assert.Equal(t, PaymentConfirmed, p.Status)
	assert.Equal(t, "mp-1", p.MPPaymentID)
}

func TestPayment_Confirm_InvalidFromNonPending(t *testing.T) {
	p := newTestPayment()
	require.NoError(t, p.Confirm("mp-1"))
	err := p.Confirm("mp-1")
	assert.ErrorIs(t, err, ErrInvalidPaymentTransition)
}

func TestPayment_Fail_FromPending(t *testing.T) {
	p := newTestPayment()
	require.NoError(t, p.Fail("mp-1"))
	assert.Equal(t, PaymentFailed, p.Status)
}

func TestPayment_Fail_InvalidFromNonPending(t *testing.T) {
	p := newTestPayment()
	require.NoError(t, p.Fail("mp-1"))
	err := p.Fail("mp-1")
	assert.ErrorIs(t, err, ErrInvalidPaymentTransition)
}

func TestPayment_Refund_FromConfirmed(t *testing.T) {
	p := newTestPayment()
	require.NoError(t, p.Confirm("mp-1"))
	require.NoError(t, p.Refund())
	assert.Equal(t, PaymentRefunded, p.Status)
}

func TestPayment_Refund_InvalidFromPending(t *testing.T) {
	p := newTestPayment()
	err := p.Refund()
	assert.ErrorIs(t, err, ErrInvalidPaymentTransition)
}

func TestPayment_Refund_InvalidFromFailed(t *testing.T) {
	p := newTestPayment()
	require.NoError(t, p.Fail("mp-1"))
	err := p.Refund()
	assert.ErrorIs(t, err, ErrInvalidPaymentTransition)
}
