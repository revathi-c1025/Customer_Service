
package customers

import (
    "database/sql"
    "customer/src/models"
)

func CreateEntity(db *sql.DB, e models.Entity) error {
    _, err := db.Exec("INSERT INTO entities (name) VALUES ($1)", e.Name)
    return err
}

func GetEntity(db *sql.DB, id int) (models.Entity, error) {
    var e models.Entity
    err := db.QueryRow("SELECT id, name FROM entities WHERE id=$1", id).Scan(&e.ID, &e.Name)
    return e, err
}

func UpdateEntity(db *sql.DB, e models.Entity) error {
    _, err := db.Exec("UPDATE entities SET name=$1 WHERE id=$2", e.Name, e.ID)
    return err
}

func DeleteEntity(db *sql.DB, id int) error {
    _, err := db.Exec("DELETE FROM entities WHERE id=$1", id)
    return err
}
