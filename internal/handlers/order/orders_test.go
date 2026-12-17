package order

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ordermocks "go-pet-shop/internal/handlers/order/mocks"
	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/go-chi/chi"
	testifymock "github.com/stretchr/testify/mock"
)

func TestCreateOrder_Success(t *testing.T) {
	wantOrder := models.Order{UserID: 2, TotalPrice: 18.5}
	mock := ordermocks.NewOrders(t)
	mock.On("CreateOrder", testifymock.Anything, wantOrder).
		Return(10, nil).
		Once()

	request := httptest.NewRequest(
		http.MethodPost,
		"/orders",
		strings.NewReader(`{"UserID":2,"TotalPrice":18.5}`),
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.CreateOrder(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", recorder.Code)
	}
}

func TestCreateOrder_InvalidJSON(t *testing.T) {
	mock := ordermocks.NewOrders(t)
	request := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"UserID":`))
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.CreateOrder(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}
}

func TestCreateOrder_InvalidInput(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "missing user ID", body: `{"TotalPrice":18.5}`},
		{name: "negative user ID", body: `{"UserID":-1,"TotalPrice":18.5}`},
		{name: "negative total", body: `{"UserID":2,"TotalPrice":-1}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := ordermocks.NewOrders(t)
			request := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(tt.body))
			recorder := httptest.NewRecorder()
			handler := New(slog.Default(), mock)

			handler.CreateOrder(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", recorder.Code)
			}
		})
	}
}

func TestCreateOrder_UserNotFound(t *testing.T) {
	order := models.Order{UserID: 2, TotalPrice: 18.5}
	mock := ordermocks.NewOrders(t)
	mock.On("CreateOrder", testifymock.Anything, order).
		Return(0, storage.ErrNotFound).
		Once()
	request := httptest.NewRequest(
		http.MethodPost,
		"/orders",
		strings.NewReader(`{"UserID":2,"TotalPrice":18.5}`),
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.CreateOrder(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.Code)
	}
}

func TestCreateOrder_StorageError(t *testing.T) {
	order := models.Order{UserID: 2, TotalPrice: 18.5}
	mock := ordermocks.NewOrders(t)
	mock.On("CreateOrder", testifymock.Anything, order).
		Return(0, errors.New("database error")).
		Once()

	request := httptest.NewRequest(
		http.MethodPost,
		"/orders",
		strings.NewReader(`{"UserID":2,"TotalPrice":18.5}`),
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.CreateOrder(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", recorder.Code)
	}
}

func TestPlaceOrder_Success(t *testing.T) {
	email := "vlad@example.com"
	items := []models.OrderItem{{ProductID: 4, Quantity: 2}}
	mock := ordermocks.NewOrders(t)
	mock.On("PlaceOrder", testifymock.Anything, email, items).
		Return(10, nil).
		Once()

	request := httptest.NewRequest(
		http.MethodPost,
		"/orders",
		strings.NewReader(`{"user_email":"vlad@example.com","items":[{"ProductID":4,"Quantity":2}]}`),
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.PlaceOrder(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", recorder.Code)
	}

	var response struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.ID != 10 {
		t.Fatalf("expected order ID 10, got %d", response.ID)
	}
}

func TestPlaceOrder_InvalidRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid JSON", body: `{"user_email":`},
		{name: "empty email", body: `{"user_email":" ","items":[{"ProductID":1,"Quantity":1}]}`},
		{name: "empty items", body: `{"user_email":"vlad@example.com","items":[]}`},
		{name: "missing items", body: `{"user_email":"vlad@example.com"}`},
		{name: "invalid product ID", body: `{"user_email":"vlad@example.com","items":[{"ProductID":0,"Quantity":1}]}`},
		{name: "invalid quantity", body: `{"user_email":"vlad@example.com","items":[{"ProductID":1,"Quantity":0}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := ordermocks.NewOrders(t)
			request := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(tt.body))
			recorder := httptest.NewRecorder()
			handler := New(slog.Default(), mock)

			handler.PlaceOrder(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", recorder.Code)
			}
		})
	}
}

func TestPlaceOrder_StorageErrors(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		expectedStatus int
	}{
		{name: "user not found", err: storage.ErrNotFound, expectedStatus: http.StatusNotFound},
		{name: "product not found", err: storage.ErrNotFound, expectedStatus: http.StatusNotFound},
		{name: "insufficient stock", err: storage.ErrInvalidInput, expectedStatus: http.StatusConflict},
		{name: "storage failure", err: errors.New("database error"), expectedStatus: http.StatusInternalServerError},
	}

	email := "vlad@example.com"
	items := []models.OrderItem{{ProductID: 4, Quantity: 2}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := ordermocks.NewOrders(t)
			mock.On("PlaceOrder", testifymock.Anything, email, items).
				Return(0, tt.err).
				Once()

			request := httptest.NewRequest(
				http.MethodPost,
				"/orders",
				strings.NewReader(`{"user_email":"vlad@example.com","items":[{"ProductID":4,"Quantity":2}]}`),
			)
			recorder := httptest.NewRecorder()
			handler := New(slog.Default(), mock)

			handler.PlaceOrder(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Fatalf("expected status %d, got %d", tt.expectedStatus, recorder.Code)
			}
		})
	}
}

func TestAddOrderItem_UsesOrderIDFromPath(t *testing.T) {
	mock := ordermocks.NewOrders(t)
	mock.On("AddOrderItem", testifymock.Anything, models.OrderItem{
		OrderID: 10, ProductID: 4, Quantity: 2,
	}).Return(nil).Once()

	request := requestWithOrderParams(
		http.MethodPost,
		"/orders/10/items",
		`{"OrderID":99,"ProductID":4,"Quantity":2}`,
		map[string]string{"id": "10"},
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.AddOrderItem(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", recorder.Code)
	}
}

func TestAddOrderItem_InvalidQuantity(t *testing.T) {
	mock := ordermocks.NewOrders(t)
	request := requestWithOrderParams(
		http.MethodPost,
		"/orders/10/items",
		`{"ProductID":4,"Quantity":0}`,
		map[string]string{"id": "10"},
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.AddOrderItem(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}
}

func TestAddOrderItem_NotFound(t *testing.T) {
	mock := ordermocks.NewOrders(t)
	mock.On("AddOrderItem", testifymock.Anything, models.OrderItem{
		OrderID: 10, ProductID: 4, Quantity: 2,
	}).Return(storage.ErrNotFound).Once()

	request := requestWithOrderParams(
		http.MethodPost,
		"/orders/10/items",
		`{"ProductID":4,"Quantity":2}`,
		map[string]string{"id": "10"},
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.AddOrderItem(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.Code)
	}
}

func TestGetOrderByID_Success(t *testing.T) {
	wantOrder := models.Order{ID: 10, UserID: 2, TotalPrice: 18.5}
	wantItems := []models.OrderItem{{ID: 1, OrderID: 10, ProductID: 4, Quantity: 2}}
	mock := ordermocks.NewOrders(t)
	mock.On("GetOrderByID", testifymock.Anything, 10).
		Return(wantOrder, nil).
		Once()
	mock.On("GetOrderItemsByOrderID", testifymock.Anything, 10).
		Return(wantItems, nil).
		Once()

	request := requestWithOrderParams(
		http.MethodGet,
		"/orders/10",
		"",
		map[string]string{"id": "10"},
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetOrderByID(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	var got struct {
		Order models.Order       `json:"order"`
		Items []models.OrderItem `json:"items"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got.Order != wantOrder || len(got.Items) != 1 || got.Items[0] != wantItems[0] {
		t.Fatalf("unexpected order response: %+v", got)
	}
}

func TestGetOrderByID_NotFound(t *testing.T) {
	mock := ordermocks.NewOrders(t)
	mock.On("GetOrderByID", testifymock.Anything, 99).
		Return(models.Order{}, storage.ErrNotFound).
		Once()

	request := requestWithOrderParams(
		http.MethodGet,
		"/orders/99",
		"",
		map[string]string{"id": "99"},
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetOrderByID(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.Code)
	}
}

func TestGetOrderByID_ItemsError(t *testing.T) {
	mock := ordermocks.NewOrders(t)
	mock.On("GetOrderByID", testifymock.Anything, 10).
		Return(models.Order{ID: 10}, nil).
		Once()
	mock.On("GetOrderItemsByOrderID", testifymock.Anything, 10).
		Return([]models.OrderItem(nil), errors.New("database error")).
		Once()

	request := requestWithOrderParams(
		http.MethodGet,
		"/orders/10",
		"",
		map[string]string{"id": "10"},
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetOrderByID(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", recorder.Code)
	}
}

func TestGetOrdersByUserEmail_Success(t *testing.T) {
	email := "vlad@example.com"
	want := []models.Order{{ID: 10, UserID: 2, TotalPrice: 18.5}}
	mock := ordermocks.NewOrders(t)
	mock.On("GetOrdersByUserEmail", testifymock.Anything, email).
		Return(want, nil).
		Once()

	request := requestWithOrderParams(
		http.MethodGet,
		"/users/"+email+"/orders",
		"",
		map[string]string{"email": email},
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetOrdersByUserEmail(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}
}

func TestGetOrdersByUserEmail_Empty(t *testing.T) {
	email := "vlad@example.com"
	mock := ordermocks.NewOrders(t)
	mock.On("GetOrdersByUserEmail", testifymock.Anything, email).
		Return([]models.Order{}, nil).
		Once()

	request := requestWithOrderParams(
		http.MethodGet,
		"/users/"+email+"/orders",
		"",
		map[string]string{"email": email},
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetOrdersByUserEmail(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	var got []models.Order
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("expected empty array, got %+v", got)
	}
}

func TestGetOrdersByUserEmail_NotFound(t *testing.T) {
	email := "vlad@example.com"
	mock := ordermocks.NewOrders(t)
	mock.On("GetOrdersByUserEmail", testifymock.Anything, email).
		Return([]models.Order(nil), storage.ErrNotFound).
		Once()

	request := requestWithOrderParams(
		http.MethodGet,
		"/users/"+email+"/orders",
		"",
		map[string]string{"email": email},
	)
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetOrdersByUserEmail(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.Code)
	}
}

func requestWithOrderParams(method, path, body string, params map[string]string) *http.Request {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	routeContext := chi.NewRouteContext()
	for key, value := range params {
		routeContext.URLParams.Add(key, value)
	}
	return request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
}
