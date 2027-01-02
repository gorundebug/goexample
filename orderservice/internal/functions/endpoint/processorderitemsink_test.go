package endpoint

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/gorundebug/servicelib/datasink/grpc/testgrpcsink"

	"github.com/gorundebug/inventory_service_api/pkg/generated/proto/inventoryserviceapi/processorderitem"
	"github.com/gorundebug/model_go/pkg/types"
)

// Reserve inventory for one order item using its order ID, item ID, SKU, and quantity. Return the available quantity,
// reservation outcome, and status. The caller combines this response with the original identity, requested quantity,
// and unit price. If the inventory call fails, the caller returns a non-reserved PROCESSING_ERROR result with the
// failure message.

func TestProcessOrderItemSink_Send(t *testing.T) {
	t.Skip("not yet implemented") // TODO: remove when implementation is ready
	f := &ProcessOrderItemSink{}
	var value *types.OrderItem
	// TODO: populate value and the response of the server; check request in the function
	got := testgrpcsink.Unary(context.Background(), f, value, func(_ context.Context, request *processorderitem.ProcessOrderItemRequest) (*processorderitem.ProcessOrderItemResponse, error) {
		return &processorderitem.ProcessOrderItemResponse{}, nil
	})
	assert.NoError(t, got.Err)
	assert.Len(t, got.Requests, 1)
	assert.Len(t, got.Collected, 1) // TODO: check what the graph got
}

func TestProcessOrderItemSink_ServerFailure(t *testing.T) {
	t.Skip("not yet implemented") // TODO: remove when implementation is ready
	f := &ProcessOrderItemSink{}
	var value *types.OrderItem
	// TODO: populate value
	got := testgrpcsink.Unary(context.Background(), f, value, func(context.Context, *processorderitem.ProcessOrderItemRequest) (*processorderitem.ProcessOrderItemResponse, error) {
		return nil, context.DeadlineExceeded
	})
	assert.Len(t, got.Requests, 1)
	// The graph must learn about the failure, by a value or by the error output.
	assert.NotZero(t, len(got.Collected)+len(got.Errors)) // TODO: check what it got
}
