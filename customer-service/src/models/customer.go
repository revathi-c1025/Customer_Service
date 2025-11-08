
package models

type Customer struct {
    ID        int    `json:"id"`
    Name      string `json:"name"`
    KYCStatus string `json:"kyc_status"`
}
