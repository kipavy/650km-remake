package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

var (
	ErrNoTrade     = errors.New("store: no such trade")
	ErrTradeClosed = errors.New("store: the trade is no longer pending")
	ErrTradeQuota  = errors.New("store: no trade left today")
	// ErrTradeQuotaOther is ErrTradeQuota for the proposer of the trade being accepted.
	ErrTradeQuotaOther = errors.New("store: no trade left today for the proposer")
)

// States of a trade.
const (
	TradePending   = "en_attente"
	TradeAccepted  = "acceptee"
	TradeRefused   = "refusee"
	TradeCancelled = "annulee"
	TradeExpired   = "expiree"
)

// Trade is a trade proposal from a player to a friend.
type Trade struct {
	ID                 int64
	From, To           int64
	FromLogin, ToLogin string
	Give, Want         map[string]int // given by From, asked to To
	Island, Cell       string         // the proposer's position at creation
	Created, Expires   time.Time
	State              string
	Decided            time.Time // zero while pending
}

const tradeSelect = `SELECT t.id, t.from_uid, t.to_uid, uf.login, ut.login, t.give_json, t.want_json, t.island, t.cell,
	t.created_at, t.expires_at, t.state, COALESCE(t.decided_at, 0)
	FROM trades t JOIN users uf ON uf.id = t.from_uid JOIN users ut ON ut.id = t.to_uid `

func scanTrade(sc interface{ Scan(...any) error }) (Trade, error) {
	var t Trade
	var give, want string
	var created, expires, decided int64
	if err := sc.Scan(&t.ID, &t.From, &t.To, &t.FromLogin, &t.ToLogin, &give, &want, &t.Island, &t.Cell,
		&created, &expires, &t.State, &decided); err != nil {
		return t, err
	}
	if err := json.Unmarshal([]byte(give), &t.Give); err != nil {
		return t, err
	}
	if err := json.Unmarshal([]byte(want), &t.Want); err != nil {
		return t, err
	}
	t.Created, t.Expires = time.Unix(created, 0), time.Unix(expires, 0)
	if decided != 0 {
		t.Decided = time.Unix(decided, 0)
	}
	return t, nil
}

// Trade returns trade id when uid is one of its two players; any other id is ErrNoTrade.
func (s *Store) Trade(uid, id int64) (Trade, error) {
	t, err := scanTrade(s.db.QueryRow(tradeSelect+`WHERE t.id = ? AND (t.from_uid = ? OR t.to_uid = ?)`, id, uid, uid))
	if errors.Is(err, sql.ErrNoRows) {
		return Trade{}, ErrNoTrade
	}
	return t, err
}

// Trades lists the trades sent or received by uid, newest first.
func (s *Store) Trades(uid int64) ([]Trade, error) {
	rows, err := s.db.Query(tradeSelect+`WHERE t.from_uid = ? OR t.to_uid = ? ORDER BY t.created_at DESC, t.id DESC LIMIT 100`, uid, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Trade
	for rows.Next() {
		t, err := scanTrade(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// concludedSince counts the trades uid concluded since since, as proposer or recipient.
func concludedSince(ctx context.Context, q querier, uid int64, since time.Time) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM trades WHERE (from_uid = ? OR to_uid = ?) AND state = ? AND decided_at >= ?`,
		uid, uid, TradeAccepted, since.Unix()).Scan(&n)
	return n, err
}

// proposalsLeft is the number of proposals uid may still send: game.ProposalsPerDay created since since (cancelled ones
// included, guess), and none beyond the trades that can still be concluded (guess).
func proposalsLeft(ctx context.Context, q querier, uid int64, since time.Time) (int, error) {
	concluded, err := concludedSince(ctx, q, uid, since)
	if err != nil {
		return 0, err
	}
	var sent int
	err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM trades WHERE from_uid = ? AND created_at >= ?`, uid, since.Unix()).Scan(&sent)
	return max(min(game.ProposalsPerDay-sent, game.TradesPerDay-concluded), 0), err
}

// TradesLeft is the number of proposals uid may still send since the start of the trade day (game.TradeDayStart).
func (s *Store) TradesLeft(uid int64, since time.Time) (int, error) {
	return proposalsLeft(context.Background(), s.db, uid, since)
}

// ProposeTrade records a proposal from a player to a friend, at the proposer's position pos, and notifies the friend.
// The proposals of the day are limited (proposalsLeft). The offer is validated by the caller (game.ValidateOffer).
func (s *Store) ProposeTrade(from, to int64, give, want map[string]int, pos game.Pos, since, now time.Time) (int64, error) {
	if want == nil {
		want = map[string]int{}
	}
	g, err := json.Marshal(give)
	if err != nil {
		return 0, err
	}
	w, err := json.Marshal(want)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.immediate(func(ctx context.Context, c *sql.Conn) error {
		if from == to {
			return ErrSelf
		}
		ok, err := areFriends(ctx, c, from, to)
		if err != nil {
			return err
		}
		if !ok {
			return ErrNotFriend
		}
		left, err := proposalsLeft(ctx, c, from, since)
		if err != nil {
			return err
		}
		if left == 0 {
			return ErrTradeQuota
		}
		res, err := c.ExecContext(ctx, `INSERT INTO trades(from_uid, to_uid, give_json, want_json, island, cell, created_at, expires_at)
			VALUES(?, ?, ?, ?, ?, ?, ?, ?)`, from, to, string(g), string(w), pos.Island, content.CellLabel(pos.Row, pos.Col),
			now.Unix(), now.Add(game.TradeExpiry).Unix())
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		var login string
		if err := c.QueryRowContext(ctx, `SELECT login FROM users WHERE id = ?`, from).Scan(&login); err != nil {
			return err
		}
		return notify(ctx, c, to, KindTrade, id, "Proposition de troc", login+" vous propose un troc.", now) // guess
	})
	return id, err
}

// decide moves a pending trade of uid (the recipient, or the proposer with byProposer) to state; n is 0 when it is not
// pending any more, or not uid's.
func decide(ctx context.Context, q querier, uid, id int64, state string, byProposer bool, now time.Time) (int64, error) {
	who := "to_uid"
	if byProposer {
		who = "from_uid"
	}
	res, err := q.ExecContext(ctx, `UPDATE trades SET state = ?, decided_at = ? WHERE id = ? AND `+who+` = ? AND state = ? AND expires_at > ?`,
		state, now.Unix(), id, uid, TradePending, now.Unix())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// closedOrUnknown tells why a decision changed nothing: ErrTradeClosed for a trade of uid, else ErrNoTrade.
func closedOrUnknown(ctx context.Context, q querier, uid, id int64) error {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM trades WHERE id = ? AND (from_uid = ? OR to_uid = ?)`, id, uid, uid).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return ErrNoTrade
	}
	return ErrTradeClosed
}

// AcceptTrade accepts a trade received by uid. In one WithPlayers transaction on both players it moves the trade from
// pending to accepted (UPDATE … WHERE state = 'en_attente', RowsAffected 1: two acceptances apply it once), checks
// that they are still friends, calls apply on the two states (proposer, recipient) and notifies the proposer. If any
// step fails, nothing is written: neither state, nor the trade row.
func (s *Store) AcceptTrade(uid, id int64, since, now time.Time, apply func(t Trade, from, to *game.State) error) error {
	t, err := s.Trade(uid, id)
	if err != nil {
		return err
	}
	if t.To != uid {
		return ErrNoTrade
	}
	return s.WithPlayers(t.From, t.To, func(ctx context.Context, c *sql.Conn, from, to *game.State) error {
		for _, who := range []int64{t.To, t.From} {
			n, err := concludedSince(ctx, c, who, since)
			if err != nil {
				return err
			}
			if n >= game.TradesPerDay {
				if who == t.From {
					return ErrTradeQuotaOther
				}
				return ErrTradeQuota
			}
		}
		n, err := decide(ctx, c, uid, id, TradeAccepted, false, now)
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrTradeClosed
		}
		ok, err := areFriends(ctx, c, t.From, t.To)
		if err != nil {
			return err
		}
		if !ok {
			return ErrNotFriend
		}
		if err := apply(t, from, to); err != nil {
			return err
		}
		return notify(ctx, c, t.From, KindTrade, id, "Troc accepté", t.ToLogin+" a accepté votre proposition de troc.", now) // guess
	})
}

// RefuseTrade refuses a trade received by uid and notifies the proposer.
func (s *Store) RefuseTrade(uid, id int64, now time.Time) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		n, err := decide(ctx, c, uid, id, TradeRefused, false, now)
		if err != nil {
			return err
		}
		if n != 1 {
			return closedOrUnknown(ctx, c, uid, id)
		}
		var from int64
		var login string
		if err := c.QueryRowContext(ctx, `SELECT t.from_uid, u.login FROM trades t JOIN users u ON u.id = t.to_uid WHERE t.id = ?`, id).Scan(&from, &login); err != nil {
			return err
		}
		return notify(ctx, c, from, KindTrade, id, "Troc refusé", login+" a refusé votre proposition de troc.", now) // guess
	})
}

// CancelTrade cancels a pending trade sent by uid.
func (s *Store) CancelTrade(uid, id int64, now time.Time) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		n, err := decide(ctx, c, uid, id, TradeCancelled, true, now)
		if err != nil {
			return err
		}
		if n != 1 {
			return closedOrUnknown(ctx, c, uid, id)
		}
		return nil
	})
}

// ExpireTrades moves the pending trades whose expiry has passed to expired and sends the proposer a refusal message
// (forum:46409; nothing to a full box). It is called lazily by trocs.html and messagerie.html.
func (s *Store) ExpireTrades(now time.Time) error {
	// most page views have nothing to expire: no write transaction then
	var one int
	err := s.db.QueryRow(`SELECT 1 FROM trades WHERE state = ? AND expires_at <= ? LIMIT 1`, TradePending, now.Unix()).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		rows, err := c.QueryContext(ctx, `SELECT id, from_uid, expires_at FROM trades WHERE state = ? AND expires_at <= ?`, TradePending, now.Unix())
		if err != nil {
			return err
		}
		type due struct{ id, from, exp int64 }
		var list []due
		for rows.Next() {
			var d due
			if err := rows.Scan(&d.id, &d.from, &d.exp); err != nil {
				rows.Close()
				return err
			}
			list = append(list, d)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, d := range list {
			if _, err := c.ExecContext(ctx, `UPDATE trades SET state = ?, decided_at = ? WHERE id = ? AND state = ?`, TradeExpired, d.exp, d.id, TradePending); err != nil {
				return err
			}
			if err := notify(ctx, c, d.from, KindTrade, d.id, "Troc expiré", "Votre proposition de troc a expiré.", now); err != nil { // guess
				return err
			}
		}
		return nil
	})
}
