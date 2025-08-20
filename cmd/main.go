package main

import (
	"encoding/json"
	"fmt"

	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"
)

type Order struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

type Operation struct {
	Operation string `json:"operation"`
	Status    bool   `json:"status"`
	Message   string `json:"message"`
}

type OrderCache struct {
	sync.RWMutex
	data map[string]Order
}

func NewOrderCache() *OrderCache {
	return &OrderCache{
		data: make(map[string]Order, 1000),
	}
}

func (c *OrderCache) Set(orderID string, order Order) {
	c.Lock()
	defer c.Unlock()
	c.data[orderID] = order
}

func (c *OrderCache) Get(orderID string) (Order, bool) {
	c.RLock()
	defer c.RUnlock()
	order, exist := c.data[orderID]
	return order, exist
}

func (c *OrderCache) Delete(orderID string) bool {
	c.Lock()
	defer c.Unlock()

	_, exist := c.data[orderID]
	if exist {
		delete(c.data, orderID)
		fmt.Printf("заказ с таким ID удалён: %v\n", orderID)
		return true
	}

	fmt.Printf("заказ с таким ID не удалён: %v\n", orderID)
	return false
}

func (c *OrderCache) Clear() {
	c.Lock()
	defer c.Unlock()
	c.data = make(map[string]Order, 1000)
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, "failed to encode JSON", http.StatusInternalServerError)
		fmt.Println("Анкодинг JSON не сработал")
	}
}

func main() {
	// var cache = struct {
	// 	sync.RWMutex
	// 	data map[string]Order
	// }{
	// 	data: make(map[string]Order, 1000),
	// }

	cache := NewOrderCache()

	r := chi.NewRouter()

	r.Post("/order", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req Order
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			fmt.Println("Декодирование JSON не сработало")
			return
		}
		defer r.Body.Close()

		if req.OrderID == "" {
			WriteJSON(w, http.StatusBadRequest, Operation{
				Operation: "post",
				Status:    false,
				Message:   "order_id is required",
			})

			fmt.Printf("order_id не может быть пустым: %v\n", req.OrderID)
			return
		}

		cache.Set(req.OrderID, req)

		WriteJSON(w, http.StatusCreated, req)

		b, _ := json.MarshalIndent(req, "", "  ")
		fmt.Println("Заказ добавлен:", string(b))
	})

	r.Get("/order/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		id := chi.URLParam(r, "id")

		resp, exist := cache.Get(id)
		if !exist {
			WriteJSON(w, http.StatusNotFound, Operation{
				Operation: "get",
				Status:    false,
				Message:   "order not found",
			})

			fmt.Printf("Заказа с таким ID не существует: %v\n", id)
			return
		}

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, "failed to encode JSON", http.StatusInternalServerError)
			fmt.Println("Анкодинг JSON не сработал")
			return
		}
	})

	r.Get("/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		cache.RLock()
		defer cache.RUnlock()

		if len(cache.data) == 0 {
			json.NewEncoder(w).Encode([]Order{})
			return
		}

		orders := make([]Order, 0, len(cache.data))
		for _, ord := range cache.data {
			orders = append(orders, ord)
		}

		if err := json.NewEncoder(w).Encode(orders); err != nil {
			http.Error(w, "failed ti encod JSON", http.StatusInternalServerError)
			fmt.Println("Анкодинг JSON не сработал")
		}
	})

	r.Put("/order/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		id := chi.URLParam(r, "id")

		if _, exist := cache.Get(id); !exist {
			WriteJSON(w, http.StatusNotFound, Operation{
				Operation: "put",
				Status:    false,
				Message:   "order not found",
			})
			return
		}

		var req Order
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			WriteJSON(w, http.StatusBadRequest, Operation{
				Operation: "put",
				Status:    false,
				Message:   "invalid JSON",
			})
			return
		}
		defer r.Body.Close()

		req.OrderID = id
		cache.Set(id, req)

		WriteJSON(w, http.StatusOK, Operation{
			Operation: "put",
			Status:    true,
			Message:   "order updated",
		})
	})

	r.Delete("/order/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		id := chi.URLParam(r, "id")

		del := cache.Delete(id)
		if !del {
			WriteJSON(w, http.StatusNotFound, Operation{
				Operation: "delete",
				Status:    false,
				Message:   "order not found",
			})

			fmt.Printf("Заказа с таким ID не существует: %v\n", id)
			return
		}

		WriteJSON(w, http.StatusOK, Operation{
			Operation: "delete",
			Status:    true,
			Message:   "successfully deleted",
		})
	})

	http.ListenAndServe(":8080", r)
}
