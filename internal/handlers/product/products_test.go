package product

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	productmocks "go-pet-shop/internal/handlers/product/mocks"
	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/go-chi/chi"
	testifymock "github.com/stretchr/testify/mock"
)

// Get Product - Ready
func TestGetAllProducts_Success(t *testing.T) {
	// Мокаем storage — он вернёт один продукт.
	mock := productmocks.NewProducts(t)
	mock.On("GetAllProducts", testifymock.Anything).
		Return([]models.Product{{ID: 1, Name: "Dog Food"}}, nil).
		Once()

	// Создаем HTTP-запрос GET /products
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод GetAllProducts, который является http.HandlerFunc
	handler.GetAllProducts(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}
func TestGetAllProducts_Error(t *testing.T) {
	// Мокаем storage — он будет возвращать ошибку
	mock := productmocks.NewProducts(t)
	mock.On("GetAllProducts", testifymock.Anything).
		Return([]models.Product(nil), errors.New("DB error")).
		Once()

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.GetAllProducts(w, req)

	// Ожидаем HTTP 500
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestGetProductByID_Success(t *testing.T) {
	want := models.Product{ID: 1, Name: "Dog Food", Price: 20, Stock: 5}
	mock := productmocks.NewProducts(t)
	mock.On("GetProductByID", testifymock.Anything, 1).
		Return(want, nil).
		Once()

	req := requestWithProductID("1")
	w := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetProductByID(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var got models.Product
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got != want {
		t.Fatalf("expected product %+v, got %+v", want, got)
	}
}

func TestGetProductByID_InvalidID(t *testing.T) {
	mock := productmocks.NewProducts(t)
	req := requestWithProductID("invalid")
	w := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetProductByID(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestGetProductByID_NotFound(t *testing.T) {
	mock := productmocks.NewProducts(t)
	mock.On("GetProductByID", testifymock.Anything, 99).
		Return(models.Product{}, storage.ErrNotFound).
		Once()

	req := requestWithProductID("99")
	w := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetProductByID(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}

func TestGetProductByID_RepositoryError(t *testing.T) {
	mock := productmocks.NewProducts(t)
	mock.On("GetProductByID", testifymock.Anything, 1).
		Return(models.Product{}, errors.New("DB error")).
		Once()

	req := requestWithProductID("1")
	w := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetProductByID(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

func requestWithProductID(id string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/products/"+id, nil)
	rctx := chi.NewRouteContext()
	if id != "" {
		rctx.URLParams.Add("id", id)
	}
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

// =======================
// Create Product
// =======================

func TestCreateProduct_Success(t *testing.T) {
	// TODO: Написать Unit-тест для создания продукта (200 OK)
	mock := productmocks.NewProducts(t)
	mock.On("CreateProduct", testifymock.Anything, testifymock.MatchedBy(func(p models.Product) bool {
		return p.Name == "Dog Food" && p.Price == 20 && p.Stock == 5
	})).
		Return(1, nil).
		Once()

	// Создаем HTTP-запрос POST /products
	body := `{"Name":"Dog Food", "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод CreateProduct, который является http.HandlerFunc
	handler.CreateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", w.Code)
	}

}

func TestCreateProduct_BadRequest(t *testing.T) {
	// TODO: Написать Unit-тест для создания продукта с невалидным JSON (400 Bad Request)
	mock := productmocks.NewProducts(t)

	// Создаем HTTP-запрос POST /products
	body := `{"Name":Dog Food", "Price":20, "Stock":-1}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод CreateProduct, который является http.HandlerFunc
	handler.CreateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}

}

func TestCreateProduct_Fail(t *testing.T) {
	// TODO: Написать Unit-тест для создания продукта при ошибке сервиса (500 Internal Server Error)
	mock := productmocks.NewProducts(t)
	mock.On("CreateProduct", testifymock.Anything, testifymock.Anything).
		Return(1, errors.New("DB error")).
		Once()

	// Создаем HTTP-запрос POST /products
	body := `{"Name":"Dog Food", "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод CreateProduct, который является http.HandlerFunc
	handler.CreateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}

}

// =======================
// Update Product
// =======================

func TestUpdateProduct_Success(t *testing.T) {
	// TODO: Написать Unit-тест для обновления продукта (200 OK)
	mock := productmocks.NewProducts(t)
	mock.On("UpdateProduct", testifymock.Anything, testifymock.Anything).
		Return(nil).
		Once()

	// Создаем HTTP-запрос PUT /products

	body := `{"Name":"Dog Food", "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPut, "/products/1", strings.NewReader(body))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод UpdateteProduct, который является http.HandlerFunc
	handler.UpdateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	// TODO: Написать Unit-тест для обновления продукта с невалидным JSON (400 Bad Request)
	mock := productmocks.NewProducts(t)

	// Создаем HTTP-запрос PUT /products

	body := `{"Name":"Dog Food, "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPut, "/products/1", strings.NewReader(body))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод UpdateProduct, который является http.HandlerFunc
	handler.UpdateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestUpdateProduct_Fail(t *testing.T) {
	// TODO: Написать Unit-тест для обновления продукта при ошибке сервиса (500 Internal Server Error)
	mock := productmocks.NewProducts(t)
	mock.On("UpdateProduct", testifymock.Anything, testifymock.Anything).
		Return(errors.New("BD error")).
		Once()

	// Создаем HTTP-запрос PUT /products

	body := `{"Name":"Dog Food", "Price":20, "Stock":5}`
	req := httptest.NewRequest(http.MethodPut, "/products/1", strings.NewReader(body))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод UpdateProduct, который является http.HandlerFunc
	handler.UpdateProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

// =======================
// Delete Product
// =======================

func TestDeleteProduct_Success(t *testing.T) {
	// TODO: Написать Unit-тест для удаления продукта (200 OK)
	mock := productmocks.NewProducts(t)
	mock.On("DeleteProduct", testifymock.Anything, 1).
		Return(nil).
		Once()

	// Создаем HTTP-запрос Delete /products
	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод DeleteProduct, который является http.HandlerFunc
	handler.DeleteProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	// TODO: Написать Unit-тест для удаления продукта с пустым id (400 Bad Request)
	mock := productmocks.NewProducts(t)

	// Создаем HTTP-запрос Delete /products
	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод DeleteProduct, который является http.HandlerFunc
	handler.DeleteProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestDeleteProduct_Fail(t *testing.T) {
	// TODO: Написать Unit-тест для удаления продукта при ошибке сервиса (500 Internal Server Error)
	mock := productmocks.NewProducts(t)
	mock.On("DeleteProduct", testifymock.Anything, 1).
		Return(errors.New("DB error")).
		Once()

	// Создаем HTTP-запрос Delete /products
	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод DeleteProduct, который является http.HandlerFunc
	handler.DeleteProduct(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}

func TestGetPopularProducts_Success(t *testing.T) {
	want := []models.PopularProduct{{
		ID:        1,
		Name:      "Dog Food",
		Price:     20,
		Stock:     5,
		TotalSold: 12,
	}}
	mock := productmocks.NewProducts(t)
	mock.On("GetPopularProducts", testifymock.Anything).
		Return(want, nil).
		Once()
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetPopularProducts(recorder, httptest.NewRequest(http.MethodGet, "/products/popular", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	var got []models.PopularProduct
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Fatalf("expected popular products %+v, got %+v", want, got)
	}
}

func TestGetPopularProducts_StorageError(t *testing.T) {
	mock := productmocks.NewProducts(t)
	mock.On("GetPopularProducts", testifymock.Anything).
		Return([]models.PopularProduct(nil), errors.New("database error")).
		Once()
	recorder := httptest.NewRecorder()
	handler := New(slog.Default(), mock)

	handler.GetPopularProducts(recorder, httptest.NewRequest(http.MethodGet, "/products/popular", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", recorder.Code)
	}
}
