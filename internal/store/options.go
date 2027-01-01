package store

import (
	"database/sql"
	"errors"
)

// UserOptions are the options of options.html; the zero value is the default (everything enabled).
type UserOptions struct {
	NoFlash      bool // the flash headers are not shown
	NoBulles     bool // the tooltips are disabled
	Modern       bool // the modern interface instead of the 2009 one
	BlockInvites bool // the other players cannot send a friend invitation
}

func init() {
	register("5-007-moderne", `ALTER TABLE user_options ADD COLUMN modern INTEGER NOT NULL DEFAULT 0;`)
}

// ErrUnknownOption is returned by ToggleOption for a name that is not an option.
var ErrUnknownOption = errors.New("store: unknown option")

// optionColumns maps the ?action= of options.html to its column.
var optionColumns = map[string]string{"flash": "no_flash", "bulles": "no_bulles", "amitie": "block_invites", "moderne": "modern"}

// Options returns the options of uid.
func (s *Store) Options(uid int64) (UserOptions, error) {
	var o UserOptions
	err := s.db.QueryRow(`SELECT no_flash, no_bulles, block_invites, modern FROM user_options WHERE user_id = ?`, uid).Scan(&o.NoFlash, &o.NoBulles, &o.BlockInvites, &o.Modern)
	if errors.Is(err, sql.ErrNoRows) {
		return UserOptions{}, nil
	}
	return o, err
}

// ToggleOption switches the option name (flash, bulles, moderne, amitie) of uid and returns its new value.
func (s *Store) ToggleOption(uid int64, name string) (bool, error) {
	col, ok := optionColumns[name]
	if !ok {
		return false, ErrUnknownOption
	}
	var on bool
	err := s.db.QueryRow(`INSERT INTO user_options(user_id, `+col+`) VALUES(?, 1)
		ON CONFLICT(user_id) DO UPDATE SET `+col+` = 1 - `+col+` RETURNING `+col, uid).Scan(&on)
	return on, err
}
