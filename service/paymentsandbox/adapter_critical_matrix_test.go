package paymentsandbox

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// UAP-QE 关键路径补充用例：覆盖本地模拟支付网关的输入守卫、存储错误分支
// 与未知状态透传。全部在进程内运行，不发起网络请求，不读取任何真实密钥。

type qeStatusStore struct {
	status string
}

func (s *qeStatusStore) Label() string { return "qe status store" }

func (s *qeStatusStore) CreateOrder(_ context.Context, _ StoredOrder) error { return nil }

func (s *qeStatusStore) GetOrder(_ context.Context, tradeNo string) (StoredOrder, error) {
	return StoredOrder{
		TradeNo:          tradeNo,
		Status:           s.status,
		ProviderAmount:   1000,
		ProviderCurrency: testCurrency,
	}, nil
}

func (s *qeStatusStore) Credit(_ context.Context, _ Notification, _ int64) (CreditResult, error) {
	return CreditResult{Credited: true}, nil
}

func (s *qeStatusStore) Close(_ context.Context, _ string) error { return ErrOrderNotPayable }

func TestQECriticalAdapterValidationMatrix(t *testing.T) {
	t.Run("endpoint guards", func(t *testing.T) {
		require.ErrorIs(t, validateEndpoint("", "GatewayURL", true), ErrInvalidGatewayURL)
		require.NoError(t, validateEndpoint("", "NotifyURL", false))
		require.ErrorIs(t, validateEndpoint("not-a-url", "GatewayURL", true), ErrInvalidGatewayURL)
		require.ErrorIs(t, validateEndpoint("ftp://example.test/path", "GatewayURL", true), ErrInsecureGatewayURL)
		require.NoError(t, validateEndpoint("https://qe.example.test/path", "GatewayURL", true))
	})

	t.Run("credential shape guards", func(t *testing.T) {
		assert.False(t, looksLikeRealMerchantID("1234567"))
		assert.False(t, looksLikeRealMerchantID("123abc45"))
		require.ErrorIs(t, validateCredentialShape("RANDOMSECRET", "AppID"), ErrRealLookingCredential)

		cfg := validLocalConfig()
		cfg.AppID = "RANDOMSECRET"
		require.ErrorIs(t, ValidateConfig(cfg), ErrRealLookingCredential)
	})

	t.Run("provider sandbox still fails closed after shape validation", func(t *testing.T) {
		cfg := validLocalConfig()
		cfg.Mode = ModeProviderSandbox
		cfg.CredentialsPresent = true
		require.ErrorIs(t, ValidateConfig(cfg), ErrProviderSandboxBlocked)
	})
}

func TestQECriticalMemoryStoreMatrix(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	order := StoredOrder{
		TradeNo:          "QE-MEM-ORDER",
		Status:           "created",
		Quota:            testQuota,
		ProviderAmount:   testAmount,
		ProviderCurrency: testCurrency,
	}
	require.NoError(t, store.CreateOrder(ctx, order))
	require.Error(t, store.CreateOrder(ctx, order), "duplicate order must be rejected")
	require.NoError(t, store.CreateOrder(ctx, StoredOrder{TradeNo: "QE-MEM-CLOSE", Status: "created"}))

	n := Notification{
		NotifyID:         "QE-MEM-NOTIFY",
		TradeNo:          order.TradeNo,
		TradeStatus:      TradeStatusSuccess,
		ProviderAmount:   testAmount,
		ProviderCurrency: testCurrency,
	}
	first, err := store.Credit(ctx, n, testQuota)
	require.NoError(t, err)
	assert.True(t, first.Credited)
	second, err := store.Credit(ctx, n, testQuota)
	require.NoError(t, err)
	assert.True(t, second.Duplicate)

	_, err = store.Credit(ctx, Notification{NotifyID: "QE-OTHER", TradeNo: "QE-NO-SUCH-ORDER"}, testQuota)
	require.ErrorIs(t, err, ErrOrderNotFound)
	_, err = store.GetOrder(ctx, "QE-NO-SUCH-ORDER")
	require.ErrorIs(t, err, ErrOrderNotFound)

	require.NoError(t, store.Close(ctx, "QE-MEM-CLOSE"))
	require.ErrorIs(t, store.Close(ctx, "QE-MEM-CLOSE"), ErrOrderNotPayable)
	require.ErrorIs(t, store.Close(ctx, "QE-NO-SUCH-ORDER"), ErrOrderNotFound)

	count, err := store.LedgerCount(ctx, order.TradeNo)
	require.NoError(t, err)
	assert.EqualValues(t, 1, count)
}

func TestQECriticalGatewayGuardMatrix(t *testing.T) {
	ctx := context.Background()
	gw, _ := newMemoryFixture(t)

	t.Run("create order guards", func(t *testing.T) {
		_, err := gw.CreateOrder(ctx, CreateOrderRequest{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "empty trade_no")

		_, err = gw.CreateOrder(ctx, CreateOrderRequest{TradeNo: "QE-GUARD", ProviderCurrency: testCurrency})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "must be positive")

		_, err = gw.CreateOrder(ctx, CreateOrderRequest{
			TradeNo: "QE-GUARD", Quota: testQuota, ProviderAmount: testAmount,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "empty provider_currency")
	})

	t.Run("refund guard", func(t *testing.T) {
		_, err := gw.RefundStatus(ctx, RefundRequest{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "empty refund_id")
	})

	t.Run("signed notification with invalid amount", func(t *testing.T) {
		params := map[string]string{
			"notify_id":         "QE-BAD-AMOUNT",
			"trade_no":          "QE-MEM-ORDER",
			"trade_status":      string(TradeStatusSuccess),
			"provider_amount":   "not-an-integer",
			"provider_currency": testCurrency,
			"sign_type":         "RSA2",
		}
		signature, err := gw.sign(params)
		require.NoError(t, err)
		params["sign"] = signature
		payload, err := json.Marshal(params)
		require.NoError(t, err)

		_, err = gw.ParseAndVerifyNotification(payload)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidSignature)
	})

	t.Run("unknown stored status is passed through", func(t *testing.T) {
		statusGw, err := NewLocalSimulationGateway(WithStore(&qeStatusStore{status: "unexpected"}))
		require.NoError(t, err)
		resp, err := statusGw.QueryOrder(ctx, "QE-UNKNOWN-STATUS")
		require.NoError(t, err)
		assert.True(t, resp.Found)
		assert.Equal(t, OrderState("unexpected"), resp.State)
		assert.Equal(t, TradeStatus("unexpected"), resp.TradeStatus)
	})

	t.Run("notification store error is returned", func(t *testing.T) {
		store := NewMemoryStore()
		g, err := NewLocalSimulationGateway(WithStore(store))
		require.NoError(t, err)
		payload, err := g.SerializeNotification(Notification{
			NotifyID: "QE-STORE-ERR", TradeNo: "QE-ABSENT", TradeStatus: TradeStatusSuccess,
			ProviderAmount: testAmount, ProviderCurrency: testCurrency,
		})
		require.NoError(t, err)
		_, err = g.HandleNotification(ctx, payload)
		require.True(t, errors.Is(err, ErrOrderNotFound))
	})
}
