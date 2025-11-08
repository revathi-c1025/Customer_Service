
package services

import (
    "database/sql"
    "customer-service/src/models"
)

func CreateCustomer(db *sql.DB, c models.Customer) error {
    _, err := db.Exec("INSERT INTO customers (name, kyc_status) VALUES ($1, $2)", c.Name, c.KYCStatus)
    return err
}

func GetAllCustomers(db *sql.DB) ([]models.Customer, error) {
    rows, err := db.Query("SELECT id, name, kyc_status FROM customers")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var customers []models.Customer
    for rows.Next() {
        var c models.Customer
        rows.Scan(&c.ID, &c.Name, &c.KYCStatus)
        customers = append(customers, c)
    }
    return customers, nil
}

func UpdateCustomer(db *sql.DB, c models.Customer) error {
    _, err := db.Exec("UPDATE customers SET name=$1, kyc_status=$2 WHERE id=$3", c.Name, c.KYCStatus, c.ID)
    return err
}

func DeleteCustomer(db *sql.DB, id int) error {
    _, err := db.Exec("DELETE FROM customers WHERE id=$1", id)
    return err
}
