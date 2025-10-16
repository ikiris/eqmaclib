package eqdb

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// Character represents a character in the EQ emulator database
type Character struct {
	ID      int32  `json:"id" db:"id"`
	Name    string `json:"name" db:"name"`
	Surname string `json:"surname" db:"surname"`
	Race    int32  `json:"race" db:"race"`
	Class   int32  `json:"class" db:"class"`
	Level   int32  `json:"level" db:"level"`
	ZoneID  int32  `json:"zone_id" db:"zone_id"`
	Stats   Stats  `json:"stats" db:"stats"`
}

type Account struct {
	ID             int32          `json:"id" db:"id"`
	LSAccountID    int32          `json:"lsaccount_id" db:"lsaccount_id"`
	Name           string         `json:"name" db:"name"`
	CharName       sql.NullString `json:"charname" db:"charname"`
	Status         int32          `json:"status" db:"status"`
	Revoked        bool           `json:"revoked" db:"revoked"`
	SuspendedUntil sql.NullTime   `json:"suspended_until" db:"suspendeduntil"`
	BanReason      sql.NullString `json:"ban_reason" db:"ban_reason"`
	SuspendReason  sql.NullString `json:"suspend_reason" db:"suspend_reason"`
	RevokedUntil   sql.NullTime   `json:"revoked_until" db:"revokeduntil"`
}

type LSAccount struct {
	ID            int32     `json:"id" db:"LoginServerID"`
	Name          string    `json:"account_name" db:"AccountName"`
	Password      string    `json:"password" db:"AccountPassword"`
	LastLoginDate time.Time `json:"last_login_date" db:"LastLoginDate"`
}

// Stats represents character statistics
type Stats struct {
	HP   int32 `json:"hp"`
	Mana int32 `json:"mana"`
	Str  int32 `json:"str"`
	Sta  int32 `json:"sta"`
	Agi  int32 `json:"agi"`
	Dex  int32 `json:"dex"`
	Wis  int32 `json:"wis"`
	Int  int32 `json:"int"`
	Cha  int32 `json:"cha"`
}

// Value implements the driver.Valuer interface for database storage
func (s Stats) Value() (driver.Value, error) {
	return json.Marshal(s)
}

// Scan implements the sql.Scanner interface for database retrieval
func (s *Stats) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into Stats", value)
	}

	return json.Unmarshal(bytes, s)
}

// InventoryItem represents an item in a character's inventory
type InventoryItem struct {
	SlotID   int32  `json:"slot_id" db:"slot_id"`
	ItemID   int32  `json:"item_id" db:"item_id"`
	Charges  int32  `json:"charges" db:"charges"`
	Location string `json:"location" db:"location"` // Original TAKP location string
}

// Value implements the driver.Valuer interface for database storage
func (ii InventoryItem) Value() (driver.Value, error) {
	return json.Marshal(ii)
}

// Scan implements the sql.Scanner interface for database retrieval
func (ii *InventoryItem) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into InventoryItem", value)
	}

	return json.Unmarshal(bytes, ii)
}

// Inventory represents a collection of inventory items
type Inventory []InventoryItem

// Value implements the driver.Valuer interface for database storage
func (i Inventory) Value() (driver.Value, error) {
	return json.Marshal(i)
}

// Scan implements the sql.Scanner interface for database retrieval
func (i *Inventory) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into Inventory", value)
	}

	return json.Unmarshal(bytes, i)
}

// ListCharactersRequest represents parameters for listing characters
type ListCharactersRequest struct {
	AccountID int32 `json:"account_id"`
}

// ItemName represents an item with its name
type ItemName struct {
	ID   int32  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}
