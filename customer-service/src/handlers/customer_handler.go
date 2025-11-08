
package handlers

import (
    "customer-service/src/middlewares"
    "encoding/json"
    "net/http"
    "strconv"
    "customer-service/src/models"
    "customer-service/src/services"
    "database/sql"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var requestCount = prometheus.NewCounter(prometheus.CounterOpts{
    Name: "customer_requests_total",
    Help: "Total number of requests to customer service",
})

func init() {
    prometheus.MustRegister(requestCount)
}

func SetupRoutes(db *sql.DB) http.Handler {
    mux := http.NewServeMux()
    mux.Handle("/metrics", promhttp.Handler())
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    mux.HandleFunc("/customers", func(w http.ResponseWriter, r *http.Request) {
        requestCount.Inc()
        switch r.Method {
        case http.MethodGet:
            customers, err := services.GetAllCustomers(db)
            if err != nil {
                http.Error(w, "Failed to fetch customers", http.StatusInternalServerError)
                return
            }
            json.NewEncoder(w).Encode(customers)
        case http.MethodPost:
            var c models.Customer
            json.NewDecoder(r.Body).Decode(&c)
            err := services.CreateCustomer(db, c)
            if err != nil {
                http.Error(w, "Failed to create customer", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusCreated)
        case http.MethodPut:
            var c models.Customer
            json.NewDecoder(r.Body).Decode(&c)
            err := services.UpdateCustomer(db, c)
            if err != nil {
                http.Error(w, "Failed to update customer", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusOK)
        case http.MethodDelete:
            idStr := r.URL.Query().Get("id")
            id, _ := strconv.Atoi(idStr)
            err := services.DeleteCustomer(db, id)
            if err != nil {
                http.Error(w, "Failed to delete customer", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusOK)
        }
    })
    return middlewares.AuthMiddleware(mux)
}
