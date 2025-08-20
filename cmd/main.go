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
			w.WriteHeader(http.StatusBadRequest)

			if err := json.NewEncoder(w).Encode(Operation{
				Operation: "post",
				Status:    false,
				Message:   "order_id is required",
			},
			); err != nil {
				http.Error(w, "failed to encode JSON", http.StatusInternalServerError)
				fmt.Println("Анкодинг JSON не сработал")
			}

			fmt.Printf("order_id не может быть пустым: %v\n", req.OrderID)
			return
		}

		cache.Set(req.OrderID, req)

		json.NewEncoder(w).Encode(req)

		b, _ := json.MarshalIndent(req, "", "  ")
		fmt.Println("Заказ добавлен:", string(b))
	})

	r.Get("/order/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		id := chi.URLParam(r, "id")

		resp, exist := cache.Get(id)
		if !exist {
			w.WriteHeader(http.StatusNotFound)
			if err := json.NewEncoder(w).Encode(Operation{
				Operation: "get",
				Status:    false,
				Message:   "order not found",
			},
			); err != nil {
				http.Error(w, "failed to encode JSON", http.StatusInternalServerError)
				fmt.Println("Анкодинг JSON не сработал")
			}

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

	r.Delete("/order/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		id := chi.URLParam(r, "id")

		del := cache.Delete(id)
		if !del {
			w.WriteHeader(http.StatusNotFound)
			if err := json.NewEncoder(w).Encode(Operation{
				Operation: "get",
				Status:    false,
				Message:   "order not found",
			},
			); err != nil {
				http.Error(w, "failed to encode JSON", http.StatusInternalServerError)
				fmt.Println("Анкодинг JSON не сработал")
			}

			fmt.Printf("Заказа с таким ID не существует: %v\n", id)
			return
		}

		if err := json.NewEncoder(w).Encode(Operation{
			Operation: "delete",
			Status:    true,
			Message:   "successfully deleted",
		}); err != nil {
			http.Error(w, "failed to encode JSON", http.StatusInternalServerError)
			fmt.Println("Анкодинг JSON не сработал")
			return
		}
	})

	http.ListenAndServe(":8080", r)
}
