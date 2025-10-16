package eqdb

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// GetCharacter retrieves a character by ID
func (c *client) GetCharacter(ctx context.Context, accountID int32, characterID int32) (*Character, Inventory, error) {
	// Get character data
	charQuery := `
		SELECT id, name, race, class, level, zone_id, cur_hp, mana, str, sta, agi, dex, wis, ` + "`int`" + `, cha
		FROM character_data
		WHERE id = ? AND account_id = ?
	`

	var char Character
	err := c.db.QueryRowContext(ctx, charQuery, characterID, accountID).Scan(
		&char.ID, &char.Name, &char.Race, &char.Class, &char.Level,
		&char.ZoneID, &char.Stats.HP, &char.Stats.Mana, &char.Stats.Str, &char.Stats.Sta,
		&char.Stats.Agi, &char.Stats.Dex, &char.Stats.Wis, &char.Stats.Int, &char.Stats.Cha,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, fmt.Errorf("character not found")
		}
		return nil, nil, fmt.Errorf("failed to query character: %w", err)
	}

	// Get inventory
	inventoryQuery := `
		SELECT slotid, itemid, charges
		FROM character_inventory
		WHERE id = ?
		ORDER BY slotid
	`

	rows, err := c.db.QueryContext(ctx, inventoryQuery, characterID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query inventory: %w", err)
	}
	defer rows.Close()

	var inventory Inventory
	for rows.Next() {
		var item InventoryItem
		err := rows.Scan(&item.SlotID, &item.ItemID, &item.Charges)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to scan inventory item: %w", err)
		}
		inventory = append(inventory, item)
	}

	return &char, inventory, nil
}

// ListCharacters retrieves characters for a user with pagination
func (c *client) ListCharacters(ctx context.Context, req ListCharactersRequest) ([]Character, error) {
	// Get total count
	countQuery := `SELECT COUNT(*) FROM character_data WHERE account_id = ?`
	var totalCount int32
	err := c.db.QueryRowContext(ctx, countQuery, req.AccountID).Scan(&totalCount)
	if err != nil {
		return nil, fmt.Errorf("failed to count characters: %w", err)
	}

	// Get characters with pagination
	charactersQuery := `
		SELECT id, name, race, class, level, zone_id, x, y, z, cur_hp, mana, str, sta, agi, dex, wis, ` + "`int`" + `, cha, last_login
		FROM character_data
		WHERE account_id = ?
		ORDER BY last_login DESC
	`

	rows, err := c.db.QueryContext(ctx, charactersQuery, req.AccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to query characters: %w", err)
	}
	defer rows.Close()

	var characters []Character
	for rows.Next() {
		var char Character
		var x, y, z float32
		var lastLogin int32
		err := rows.Scan(
			&char.ID, &char.Name, &char.Race, &char.Class, &char.Level,
			&char.ZoneID, &x, &y, &z, &char.Stats.HP, &char.Stats.Mana, &char.Stats.Str, &char.Stats.Sta,
			&char.Stats.Agi, &char.Stats.Dex, &char.Stats.Wis, &char.Stats.Int, &char.Stats.Cha, &lastLogin,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan character: %w", err)
		}
		characters = append(characters, char)
	}

	return characters, nil
}

// GetAccount retrieves an account by name
func (c *client) GetAccount(ctx context.Context, name string) (*Account, error) {
	query := `
		SELECT id, lsaccount_id, name, charname, status, revoked, 
		       suspendeduntil, ban_reason, suspend_reason, revokeduntil
		FROM account
		WHERE name = ?
	`

	var account Account
	err := c.db.QueryRowContext(ctx, query, name).Scan(
		&account.ID, &account.LSAccountID, &account.Name, &account.CharName,
		&account.Status, &account.Revoked, &account.SuspendedUntil,
		&account.BanReason, &account.SuspendReason,
		&account.RevokedUntil,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("account not found")
		}
		return nil, fmt.Errorf("failed to query account: %w", err)
	}

	return &account, nil
}

// GetLSAccount retrieves a login server account by name
func (c *client) GetLSAccount(ctx context.Context, name string) (*LSAccount, error) {
	query := `
		SELECT LoginServerID, AccountName, AccountPassword, LastLoginDate
		FROM tblLoginServerAccounts
		WHERE AccountName = ?
	`

	var lsAccount LSAccount
	err := c.db.QueryRowContext(ctx, query, name).Scan(
		&lsAccount.ID, &lsAccount.Name, &lsAccount.Password, &lsAccount.LastLoginDate,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("login server account not found")
		}
		return nil, fmt.Errorf("failed to query login server account: %w", err)
	}

	return &lsAccount, nil
}

// ValidateCredentials validates username and password against the login server
func (c *client) ValidateCredentials(ctx context.Context, username, password string) (*Account, error) {
	// First get the login server account to validate credentials
	lsAccount, err := c.GetLSAccount(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	// Verify password using TAkP-style hashing
	if !VerifyPassword(password, lsAccount.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Get the associated account
	account, err := c.GetAccount(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get account details: %w", err)
	}

	if account.Revoked {
		return nil, fmt.Errorf("account is revoked")
	}

	// Check if account is currently suspended
	if account.SuspendedUntil.Valid && account.SuspendedUntil.Time.After(time.Now()) {
		return nil, fmt.Errorf("account is suspended until %v", account.SuspendedUntil.Time)
	}

	return account, nil
}

// CreateLSAccount creates a new login server account with properly hashed password
func (c *client) CreateLSAccount(ctx context.Context, username, password string) error {
	// Hash the password before storing
	hashedPassword := HashPassword(password)

	query := `
		INSERT INTO tblLoginServerAccounts (AccountName, AccountPassword, LastLoginDate)
		VALUES (?, ?, NOW())
	`

	_, err := c.db.ExecContext(ctx, query, username, hashedPassword)
	if err != nil {
		return fmt.Errorf("failed to create login server account: %w", err)
	}

	return nil
}

// UpdateLSAccountPassword updates an existing login server account password
func (c *client) UpdateLSAccountPassword(ctx context.Context, username, newPassword string) error {
	// Hash the new password before storing
	hashedPassword := HashPassword(newPassword)

	query := `
		UPDATE tblLoginServerAccounts 
		SET AccountPassword = ?, LastLoginDate = NOW()
		WHERE AccountName = ?
	`

	result, err := c.db.ExecContext(ctx, query, hashedPassword, username)
	if err != nil {
		return fmt.Errorf("failed to update login server account password: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no account found with username: %s", username)
	}

	return nil
}

// UpdateInventory updates a character's inventory
func (c *client) UpdateInventory(ctx context.Context, characterID int32, accountID int32, inventory Inventory) error {
	// Start a transaction
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			// Log rollback error but don't return it as the main error has already been set
			_ = rollbackErr
		}
	}()

	// Verify character belongs to account
	var exists bool
	err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM character_data WHERE id = ? AND account_id = ?)", characterID, accountID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to verify character ownership: %w", err)
	}
	if !exists {
		return fmt.Errorf("character not found or access denied")
	}

	// Delete existing inventory
	_, err = tx.ExecContext(ctx, "DELETE FROM character_inventory WHERE id = ?", characterID)
	if err != nil {
		return fmt.Errorf("failed to delete existing inventory: %w", err)
	}

	// Insert new inventory items
	for _, item := range inventory {
		_, err = tx.ExecContext(ctx,
			"INSERT INTO character_inventory (id, slotid, itemid, charges) VALUES (?, ?, ?, ?)",
			characterID, item.SlotID, item.ItemID, item.Charges)
		if err != nil {
			return fmt.Errorf("failed to insert inventory item: %w", err)
		}
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetItemNames retrieves item names for the given item IDs
func (c *client) GetItemNames(ctx context.Context, itemIDs []int32) (map[int32]string, error) {
	if len(itemIDs) == 0 {
		return make(map[int32]string), nil
	}

	// Build the query with placeholders for IN clause
	placeholders := make([]string, len(itemIDs))
	args := make([]interface{}, len(itemIDs))
	for i, id := range itemIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	// Build the IN clause string
	placeholdersStr := ""
	for i, placeholder := range placeholders {
		if i > 0 {
			placeholdersStr += ","
		}
		placeholdersStr += placeholder
	}

	query := fmt.Sprintf(`
		SELECT id, Name 
		FROM items 
		WHERE id IN (%s)
	`, placeholdersStr)

	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query item names: %w", err)
	}
	defer rows.Close()

	itemNames := make(map[int32]string)
	for rows.Next() {
		var id int32
		var name string
		err := rows.Scan(&id, &name)
		if err != nil {
			return nil, fmt.Errorf("failed to scan item name: %w", err)
		}
		itemNames[id] = name
	}

	return itemNames, nil
}
